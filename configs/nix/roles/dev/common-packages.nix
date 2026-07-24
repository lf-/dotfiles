# dev packages that are common between nixos and "env.nix" setups on non-nixos
#
# This includes everything that one would want that's not in Arch repos e.g.
{ pkgs, qyriad-nur, withHsutils, withGui ? false, wrapGui ? (x: x), withHaskell ? true }:
let
  qyriad-nur-packages = import qyriad-nur { inherit pkgs; };
in
with pkgs; builtins.filter (lib.meta.availableOn pkgs.stdenv.hostPlatform) [
  atuin
  # broken
  # cmake-language-server
  cntr
  git-credential-oauth
  # broken: https://github.com/NixOS/nixpkgs/issues/483584#issuecomment-3801579720
  # git-credential-manager
  git-absorb
  git-revise
  gitleaks
  npins
  nix-direnv
  nix-doc
  nix-eval-jobs
  nix-index
  nix-tree
  nix-fast-build
  nurl # nix url fetcher
  nixfmt
  reuse
  nil
  tinymist
  typst
  # https://github.com/NixOS/nixpkgs/pull/307337
  # diffoscope
  difftastic
  mergiraf
  ruby-lsp
  rufo
  gopls
  python3Packages.python-lsp-server
  json-diff
  postgres-language-server
  hyperfine
  taplo
  # Source code line counter
  tokei
  keep-sorted
  bat

  # fuzzy finder
  skim

  # lean version manager
  elan

  # silly file copier
  copyparty-min

  gitoxide

  # Better rust test runner
  cargo-nextest
  # Runs cargo check when you save
  # FIXME: broken???
  #cargo-watch
  # Rust snapshot test runner
  cargo-insta
  cargo-mommy

  # idk if this is a good idea due to work having a different build, but it
  # will make completions work. yolo!
  buck2-austin
  bazel-buildtools
  pyrefly

  xonsh

  xunit-viewer

  jujutsu

  rage
  age-plugin-yubikey
  age-plugin-tpm
  # kanidm_1_8

  sqlite-interactive

  simple-http-server

  clangbuildanalyzer

  comma

  nvimsplit
  vim-swapfile-header
  nvremote

  # Python package manager
  uv

  # facebook yolo run binaries from the internet tool
  dotslash

  pycrashreport

  awscli2
  awscurl
  kubectl
  kubecolor # why the heck isn't this in kubectl
  k9s

  # vibe coding nonsense
  claude-code

  # dependencies for lid
  e2fsprogs
  erofs-utils
  passt
  # firecracker # busted
  # hmm.
  go
  # Sandbox
  bubblewrap

  # FIXME: this probably should not be in here since it doesn't do much good
  # for VMs. but bleh effort.
  cyme
] ++ lib.optionals withHsutils [
  (pkgs.haskell.lib.justStaticExecutables hsutils)
] ++ lib.optionals withGui (builtins.map wrapGui [
  # qyriad-nur-packages.cinny
]) ++ lib.optionals withHaskell [
  shellcheck
  bash-language-server
  nix-output-monitor
  nix-diff
  niv
  jj-spr
  # woooow this nix package is really bad
  # codex
  # broken
  # phpPackages.php-cs-fixer
  # phpactor
]
