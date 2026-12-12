{pkgs}:
pkgs.mkShell {
  name = "link-checker";
  packages = with pkgs; [
    go
    gopls
    just
  ];
}
