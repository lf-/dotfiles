{ caddy }:
caddy.withPlugins {
  plugins = [
    "github.com/caddy-dns/acmedns@v0.6.0"
    "github.com/mholt/caddy-events-exec@v0.1.0"
  ];
  hash = "sha256-k6GwmtIqMcbDJHB/Pai5HKNhizXmiTs0tseTRs+hK98=";
}
