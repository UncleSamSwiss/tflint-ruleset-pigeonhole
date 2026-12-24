{
  description = "tflint-ruleset-pigeonhole development shell";

  # The NixOS stable branch. Dependabot updates flake.lock within this branch only:
  # moving to the next release is a deliberate edit here (docs/adr/0004-nix-flake-only-development-setup.md).
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShellNoCC {
          packages = [
            pkgs.go_1_26
            pkgs.tflint # e2e tests
            pkgs.goreleaser
            pkgs.unzip # scripts/check-dist.sh
          ];
          # The shell has no C compiler.
          CGO_ENABLED = "0";
          # Always the flake's Go: never download another toolchain.
          GOTOOLCHAIN = "local";
        };
      });
    };
}
