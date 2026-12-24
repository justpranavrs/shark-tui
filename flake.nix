{
  description = "Nix dev-shell for shark-tui";

  # nixpkgs url
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";

  outputs =
    { self, nixpkgs }:
    let
      pkgs = nixpkgs.legacyPackages.x86_64-linux;
    in
    {
      # a devshell for the go application with the neccessary packages.
      devShells.x86_64-linux.default = pkgs.mkShell {
        packages = with pkgs; [
          go
          gopls
          gotools
          golangci-lint
          lefthook
          govulncheck
        ];
      };
    };
}
