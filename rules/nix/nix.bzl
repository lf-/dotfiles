"""Packages from //configs/nix/flake.nix, overlays and all.

    load("//rules/nix:nix.bzl", "nix_package")

    nix_package(name = "gcx", attr = "pkgs.gcx", exe = "gcx")
    nix_package(name = "jq", attr = "pkgs.jq", outputs = ["bin", "man"], exe = "jq")

`buck2 run :jq -- --version` then runs `<jq-bin store path>/bin/jq`, and
`:jq[man]` is the man output. `attr` is a flake attribute as `nix build`
resolves one, so `pkgs.gcx` is `legacyPackages.<system>.pkgs.gcx`.

Each output is a symlink into /nix/store made by `nix build --out-link`, which
registers it as an indirect GC root in the same step as building it: the store
path lives as long as the buck-out symlink does. Two consequences:

- Local only, never cached: a remote worker has no /nix/store, and a cached
  symlink would dangle on any machine that hasn't built the path itself.
- The output paths must be stable (not content-based): nix records each
  symlink's location as the GC root, and buck renaming it afterwards would
  silently drop the root.

The flake is the buck-tracked tree //configs/nix:flake, so editing anything in
it re-evaluates every package; nix finds unchanged ones already built.
"""

# `nix build --out-link P` links output `out` at P, and any other output o at
# P-o: even if it's the only one built, and even if `out` isn't the default.
_LINK_PREFIX = "result"

def _link_name(output: str) -> str:
    return _LINK_PREFIX if output == "out" else "{}-{}".format(_LINK_PREFIX, output)

# Copying the flake into the store before evaluating it lets nix's eval cache
# apply: buck re-materializes the tree with fresh mtimes after every daemon
# restart, while a store path's identity is only its content.
#
# `--no-update-lock-file`: flake.lock must already match flake.nix.
# `--no-use-registries`: an input missing from `inputs` fails rather than
# resolving through whatever registry this machine has.
_BUILD_SCRIPT = """
tree=$(nix store add-path --name source "$1")
exec nix build --print-build-logs --show-trace \\
    --no-update-lock-file --no-use-registries --eval-system "$2" \\
    --out-link "$3" "path:$tree?dir=$4#$5"
"""

def _nix_package_impl(ctx: AnalysisContext) -> list[Provider]:
    names = ctx.attrs.outputs
    if not names:
        fail("outputs must name at least one output")
    if len(names) != len({n: None for n in names}):
        fail("outputs has duplicates: {}".format(names))

    links = {
        name: ctx.actions.declare_output(ctx.label.name, _link_name(name), has_content_based_path = False)
        for name in names
    }
    first = links[names[0]]

    ctx.actions.run(
        cmd_args(
            "sh",
            "-euc",
            _BUILD_SCRIPT,
            "nix_package",
            ctx.attrs._flake,
            ctx.attrs._system,
            # The links are siblings named for this prefix, so the first one's
            # directory locates it; `hidden` tells buck nix makes all of them.
            cmd_args(
                first.as_output(),
                parent = 1,
                format = "{}/" + _LINK_PREFIX,
                hidden = [link.as_output() for link in links.values()],
            ),
            ctx.attrs._flake_dir,
            # `pkgs.jq^bin,man`
            "{}^{}".format(ctx.attrs.attr, ",".join(names)),
        ),
        category = "nix_build",
        local_only = True,
        allow_cache_upload = False,
        error_handler = _nix_error_handler,
    )

    providers = [DefaultInfo(
        default_output = first,
        sub_targets = {name: [DefaultInfo(default_output = link)] for name, link in links.items()},
    )]
    if ctx.attrs.exe != None:
        providers.append(RunInfo(args = cmd_args(first, format = "{}/bin/" + ctx.attrs.exe)))
    return providers

def _nix_error_handler(ctx: ActionErrorCtx) -> list[ActionSubError]:
    if "nix: not found" in ctx.stderr or "nix: command not found" in ctx.stderr:
        return [ctx.new_sub_error(
            category = "machine_config_issue",
            message = "nix is not on the buck2 daemon's PATH, probably because it was started from somewhere that never read the shell profile (an editor's LSP, say).",
            remediation = "`buck2 kill`, then run buck again from a terminal.",
            show_in_stderr = True,
        )]
    return []

nix_package = rule(
    impl = _nix_package_impl,
    attrs = {
        "attr": attrs.string(doc = "Flake attribute, as `nix build` resolves it: `pkgs.gcx` for a nixpkgs package (with the flake's overlays), `hsutils` for one of its own packages."),
        "exe": attrs.option(attrs.string(), default = None, doc = "Program under bin/ of the first output, for `buck2 run`; usually the package's meta.mainProgram."),
        "outputs": attrs.list(attrs.string(), default = ["out"], doc = "Outputs to build, each a sub-target; the first is the default output. Nix fails the build if the package lacks one."),
        "_flake": attrs.source(allow_directory = True, default = "root//configs/nix:flake"),
        # Where flake.nix sits in that tree.
        "_flake_dir": attrs.string(default = "configs/nix"),
        # The package set to evaluate. A select rather than the evaluating
        # machine's own system, so that a package depended on as an exec dep
        # and as a target dep are each built for the platform that runs it.
        "_system": attrs.default_only(attrs.enum(
            ["aarch64-linux", "x86_64-linux", "aarch64-darwin", "x86_64-darwin"],
            default = select({
                "config//os:linux": select({
                    "config//cpu:arm64": "aarch64-linux",
                    "config//cpu:x86_64": "x86_64-linux",
                }),
                "config//os:macos": select({
                    "config//cpu:arm64": "aarch64-darwin",
                    "config//cpu:x86_64": "x86_64-darwin",
                }),
            }),
        )),
    },
)
