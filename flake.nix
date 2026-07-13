
{
  description = "Postgresql";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
  let
    system = "x86_64-linux";
    pkgs = import nixpkgs { inherit system; };
  in {
    devShells.${system}.default = pkgs.mkShell {
      packages = with pkgs; [
        postgresql
      ];

      shellHook = ''
        export DEVSHELL_NAME=dbsh
        if [ -z "$IN_ZSH" ]; then
          exec zsh
        fi
      '';
    };
  };
}
