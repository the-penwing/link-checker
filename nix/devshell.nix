{pkgs}:
pkgs.mkShell {
  name = "link-checker";
  packages = with pkgs; [
    go
    gopls
    gofumpt
    gotools
    golangci-lint
    alejandra
    just
  ];
}
