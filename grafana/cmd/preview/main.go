// Command preview serves the managed dashboards locally with `gcx dev serve`,
// against the real stack's data, regenerating them as their Go changes:
//
//	buck2 run //grafana:preview [-- extra gcx dev serve flags, e.g. --port 3001]
//
// dev serve refuses OAuth logins (it can't yet persist refreshed tokens), so
// preview borrows yours for a while: it mints a short-lived token for a Viewer
// service account, enough to run the panels' queries and nothing more, gives it
// to dev serve alone, and deletes it again on the way out.
//
// $GCX and $WATCHMAN name the tools; the //grafana:preview alias sets them.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	serviceAccount = "gcx-preview"
	tokenTTL       = 8 * time.Hour
	// Relative to the project root: what's watched, and what regenerates.
	sources   = "grafana/dashboards"
	generator = "//grafana/cmd/generate"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("preview: ")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil && ctx.Err() == nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(ctx context.Context, serveArgs []string) error {
	gcx := tool("GCX")
	watchman := tool("WATCHMAN")

	root, err := output(exec.CommandContext(ctx, "buck2", "root", "--kind", "project"))
	if err != nil {
		return err
	}
	root = strings.TrimSpace(root)

	you := grafana{gcx: gcx}
	server, err := you.server(ctx)
	if err != nil {
		return err
	}
	token, revoke, err := you.mintPreviewToken(ctx)
	if err != nil {
		return err
	}
	// Not ctx: by the time this runs it has usually been cancelled.
	defer revoke(context.Background())

	scratch, err := os.MkdirTemp("", "grafana-preview-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(scratch)

	// The token goes into a config only the preview's own gcx reads; it's
	// never on a command line, and never seen by your gcx above.
	previewConfig := "GCX_CONFIG=" + filepath.Join(scratch, "config.yaml")
	login := exec.CommandContext(ctx, gcx, "login", "preview", "--server", server)
	login.Env = append(os.Environ(), previewConfig, "GRAFANA_TOKEN="+token)
	if _, err := output(login); err != nil {
		return fmt.Errorf("gcx login with the preview token: %w", err)
	}

	manifests := filepath.Join(scratch, "manifests")
	generate := func() error {
		cmd := exec.CommandContext(ctx, "buck2", "run", "--console", "none", generator, "--", manifests)
		cmd.Dir = root
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		return cmd.Run()
	}
	if err := generate(); err != nil {
		return fmt.Errorf("generating the dashboards: %w", err)
	}

	// Whichever stops first, the user, the watcher or the server, stops all,
	// and the cleanup above waits until they have.
	ctx, stopAll := context.WithCancel(ctx)
	defer stopAll()
	errs := make(chan error, 2)
	go func() { errs <- regenerateOnChange(ctx, watchman, root, generate) }()

	serve := child(ctx, gcx, append([]string{"dev", "serve", manifests}, serveArgs...)...)
	serve.Env = append(os.Environ(), previewConfig)
	serve.Stdout, serve.Stderr = os.Stdout, os.Stderr
	go func() { errs <- serve.Run() }()

	running := cap(errs)
	var first error
	select {
	case <-ctx.Done():
	case first = <-errs:
		running--
	}
	stopAll()
	for ; running > 0; running-- {
		<-errs
	}
	return first
}

// regenerateOnChange runs generate whenever the dashboards' sources change,
// once per batch of changes. A change that doesn't build leaves the last good
// dashboards up: generate writes nothing unless everything builds.
func regenerateOnChange(ctx context.Context, watchman, root string, generate func() error) error {
	watch, err := output(exec.CommandContext(ctx, watchman, "--no-pretty", "watch-project", filepath.Join(root, sources)))
	if err != nil {
		return fmt.Errorf("watchman watch-project: %w", err)
	}
	var project struct {
		Watch        string `json:"watch"`
		RelativePath string `json:"relative_path"`
	}
	if err := json.Unmarshal([]byte(watch), &project); err != nil {
		return fmt.Errorf("watchman watch-project: %w", err)
	}

	subscribe, err := json.Marshal([]any{"subscribe", project.Watch, "grafana-preview", map[string]any{
		"relative_root": project.RelativePath,
		"expression":    []any{"anyof", []any{"suffix", "go"}, []any{"suffix", "json"}},
		"fields":        []string{"name"},
	}})
	if err != nil {
		return err
	}
	sub := child(ctx, watchman, "--no-pretty", "--json-command", "--persistent")
	sub.Stdin = strings.NewReader(string(subscribe) + "\n")
	sub.Stderr = os.Stderr
	updates, err := sub.StdoutPipe()
	if err != nil {
		return err
	}
	if err := sub.Start(); err != nil {
		return err
	}

	// Coalesce: changes that land while generate runs make one more run, not
	// one each.
	pending := make(chan struct{}, 1)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-pending:
				if err := generate(); err != nil && ctx.Err() == nil {
					log.Printf("kept the last good dashboards: %v", err)
				}
			}
		}
	}()

	lines := bufio.NewScanner(updates)
	lines.Buffer(nil, 16<<20)
	for lines.Scan() {
		var update struct {
			Error        string `json:"error"`
			Subscription string `json:"subscription"`
		}
		if err := json.Unmarshal(lines.Bytes(), &update); err != nil {
			return fmt.Errorf("watchman: %w", err)
		}
		switch {
		case update.Error != "":
			return fmt.Errorf("watchman: %s", update.Error)
		// Every update, a "fresh instance" one listing all the files
		// included: a change made while watchman is (re)crawling only
		// shows up there.
		case update.Subscription != "":
			select {
			case pending <- struct{}{}:
			default:
			}
		}
	}
	if err := sub.Wait(); err != nil {
		return fmt.Errorf("watchman subscription: %w", err)
	}
	return errors.Join(lines.Err(), errors.New("watchman subscription ended"))
}

// grafana is the stack, as whoever gcx is logged in as.
type grafana struct{ gcx string }

func (g grafana) server(ctx context.Context) (string, error) {
	out, err := output(exec.CommandContext(ctx, g.gcx, "config", "view", "--jq",
		`.stacks[.contexts[."current-context"].stack].grafana.server // ""`))
	var server string
	if err == nil {
		err = json.Unmarshal([]byte(out), &server)
	}
	if err != nil || server == "" {
		return "", fmt.Errorf("no current gcx context; run `gcx login` first (%v)", err)
	}
	return server, nil
}

// api calls the stack's HTTP API through gcx, decoding the answer into resp
// unless it's nil.
func (g grafana) api(ctx context.Context, method, path string, body, resp any) error {
	args := []string{"api", path, "-X", method, "-o", "json"}
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		args = append(args, "-d", string(b))
	}
	out, err := output(exec.CommandContext(ctx, g.gcx, args...))
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	if resp == nil {
		return nil
	}
	if err := json.Unmarshal([]byte(out), resp); err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	return nil
}

// mintPreviewToken makes a short-lived token for the preview's Viewer service
// account, creating the account the first time, and returns it with the means
// to delete it.
func (g grafana) mintPreviewToken(ctx context.Context) (string, func(context.Context), error) {
	var search struct {
		ServiceAccounts []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"serviceAccounts"`
	}
	if err := g.api(ctx, "GET", "/api/serviceaccounts/search?query="+serviceAccount, nil, &search); err != nil {
		return "", nil, err
	}
	id := 0
	for _, sa := range search.ServiceAccounts {
		if sa.Name == serviceAccount {
			id = sa.ID
		}
	}
	if id == 0 {
		log.Printf("creating the Viewer service account %s", serviceAccount)
		var created struct {
			ID int `json:"id"`
		}
		if err := g.api(ctx, "POST", "/api/serviceaccounts",
			map[string]any{"name": serviceAccount, "role": "Viewer"}, &created); err != nil {
			return "", nil, err
		}
		id = created.ID
	}
	tokens := fmt.Sprintf("/api/serviceaccounts/%d/tokens", id)

	// A preview killed too hard to clean up leaves its token to expire.
	var existing []struct {
		ID         int  `json:"id"`
		HasExpired bool `json:"hasExpired"`
	}
	if err := g.api(ctx, "GET", tokens, nil, &existing); err != nil {
		return "", nil, err
	}
	for _, t := range existing {
		if t.HasExpired {
			if err := g.api(ctx, "DELETE", fmt.Sprintf("%s/%d", tokens, t.ID), nil, nil); err != nil {
				log.Print(err)
			}
		}
	}

	var minted struct {
		ID  int    `json:"id"`
		Key string `json:"key"`
	}
	if err := g.api(ctx, "POST", tokens, map[string]any{
		"name":          fmt.Sprintf("preview-%d-%d", time.Now().Unix(), os.Getpid()),
		"secondsToLive": int(tokenTTL.Seconds()),
	}, &minted); err != nil {
		return "", nil, err
	}
	revoke := func(ctx context.Context) {
		if err := g.api(ctx, "DELETE", fmt.Sprintf("%s/%d", tokens, minted.ID), nil, nil); err != nil {
			log.Printf("couldn't delete the preview's token, which expires by itself within %v: %v", tokenTTL, err)
		}
	}
	return minted.Key, revoke, nil
}

// child is a long-running subprocess in a process group of its own, so that a
// ^C at the terminal reaches only us, and we stop it, in our own time: it can
// then neither die before we've cleaned up, nor take us with it.
func child(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// SIGINT, as from a terminal: watchman (folly) answers SIGTERM by
	// printing a stack trace as if it had crashed.
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGINT) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

// output runs a short command for its stdout, putting its stderr into the
// error if it fails.
func output(cmd *exec.Cmd) (string, error) {
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s: %w: %s", filepath.Base(cmd.Path), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func tool(env string) string {
	path := os.Getenv(env)
	if path == "" {
		log.Fatalf("$%s is unset; run me with buck2 run //grafana:preview", env)
	}
	return path
}
