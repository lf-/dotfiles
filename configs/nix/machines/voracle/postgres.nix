{ config, pkgs, ... }:
let
  basePath = "/data/postgres";
  cfg = config.services.postgresql;
in
{
  services.postgresql = {
    enable = true;
    package = pkgs.postgresql_18;
    dataDir = "${basePath}/${cfg.package.psqlSchema}";
  };
}
