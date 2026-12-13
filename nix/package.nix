{pkgs}: let
  fs = pkgs.lib.fileset;
in
  pkgs.buildGoModule {
    pname = "link-checker";
    version = "0.1.0";
    vendorHash = "sha256-gcnowoXyMKEBIkGNGbtpRI9uIDTKefmFHhLKP4meqhg=";
    src = fs.toSource {
      root = ../.;
      fileset = fs.unions [
        ../go.mod
        ../go.sum
        (fs.fileFilter (file: file.hasExt "go") ../.)
      ];
    };
    meta = with pkgs.lib; {
      description = "Command line link checker, prints unique links found on a web page.";
      homepage = "https://codeberg.org/the-penwing/link-checker";
      license = licenses.agpl3Only;
      maintainers = [
        {
          name = "Ben van Leeuwen";
          email = "thepenwing@gmail.com";
          keys = [{fingerprint = "3949 612C 4B58 A93F 3DCD  7488 A114 2068 9178 B907";}];
          github = "the-penwing";
          githubId = 93561387;
        }
      ];
    };
  }
