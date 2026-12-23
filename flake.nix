{
  description = "art-dupl — Fast, type-safe code duplication detector for Go projects";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
    gogenfilter = {
      url = "github:LarsArtmann/gogenfilter?rev=2c89a9b38171574447fddd612cd1736d361ca1f1";
      flake = false;
    };
  };

  outputs =
    inputs@{
      self,
      nixpkgs,
      flake-parts,
      treefmt-nix,
      gogenfilter,
    }:
    let
      inherit (nixpkgs) lib;

      # DERIVED from CHANGELOG.md's newest `## [X.Y.Z]` header - do NOT
      # hand-bump (the explicit string drifted through v0.7.1, v0.7.2, AND
      # v0.9.0 despite RELEASE.md's stale-bump warning; derivation is the
      # same anti-drift rule as the docs count gate). A malformed CHANGELOG
      # fails eval loudly instead of shipping a wrong version silently.
      # go build without ldflags still reports "dev"; nix build injects this.
      version =
        let
          headers = builtins.filter (l: builtins.match "## [[]([0-9]+[.][0-9]+[.][0-9]+)[]].*" l != null) (
            lib.splitString "\n" (builtins.readFile ./CHANGELOG.md)
          );
        in
        assert headers != [ ];
        builtins.head (builtins.match "## [[]([0-9]+[.][0-9]+[.][0-9]+)[]].*" (builtins.head headers));

      gogenfilterGoMod = builtins.readFile "${gogenfilter}/go.mod";
      gogenfilterGoSum = builtins.readFile "${gogenfilter}/go.sum";

      mkPackage =
        pkgs:
        {
          # Sub-packages to build from the module. The default builds the CLI;
          # `daemon-gate` builds the fleet pre-commit gate binary (scripts/
          # daemon-gate, Q1) consumed by the SystemNix pma daemon module.
          subPackages ? [ "cmd/art-dupl" ],
        }:
        let
          # buildGoModule must run the SAME go the module requires
          # (go.mod pins go 1.27.1; see .buildflow.yml for why the pin is
          # deliberate); nixpkgs' default go lags behind.
          buildGoModule = pkgs.buildGoModule.override { go = pkgs.go_1_27; };
        in
        buildGoModule {
          pname = "art-dupl";
          inherit version;

          src = lib.cleanSource ./.;

          vendorHash = "sha256-KDFTwL/tZZ484QRHbThfFTWFkHrKX3WDmuh1E3snxow=";
          proxyVendor = true;

          overrideModAttrs = _old: {
            preBuild = ''
              mkdir -p dummy
              cat > dummy/go.mod << 'DUMMYEOF'
              ${gogenfilterGoMod}
              DUMMYEOF
              cat > dummy/go.sum << 'DUMMYEOF'
              ${gogenfilterGoSum}
              DUMMYEOF
              echo 'package gogenfilter
              import (
                _ "github.com/bmatcuk/doublestar/v4"
                _ "github.com/go-faster/yaml"
              )' > dummy/dummy.go
              go mod edit -replace=github.com/LarsArtmann/gogenfilter/v3=./dummy
              go mod tidy
            '';
          };

          preBuild = ''
            # Generate at the go.mod-pinned templ version: the nixpkgs templ
            # CLI floats ahead of go.mod and emits code (e.g.
            # templruntime.NewAttributeExpression) the pinned runtime cannot
            # compile. tools.go keeps the generator inside the module graph.
            go run github.com/a-h/templ/cmd/templ generate
            mkdir -p gogenfilter-real
            cp -r ${gogenfilter}/. gogenfilter-real/
            go mod edit -replace=github.com/LarsArtmann/gogenfilter/v3=./gogenfilter-real
          '';

          ldflags = [
            "-s"
            "-w"
            "-X github.com/LarsArtmann/art-dupl/cmd.Version=${version}"
            "-X github.com/LarsArtmann/art-dupl/cmd.Commit=${self.rev or "dirty"}"
            "-X github.com/LarsArtmann/art-dupl/cmd.Date=unknown"
          ];

          env = {
            CGO_ENABLED = 0;
            GOEXPERIMENT = "jsonv2";
          };

          inherit subPackages;

          doCheck = false;

          meta = with lib; {
            description = "Fast, type-safe code duplication detector for Go projects";
            longDescription = ''
              art-dupl is a modern code duplication detection tool for Go source files.
              It analyzes abstract syntax trees (ASTs) to find structural code clones
              while ignoring literal values. Supports multiple detection algorithms,
              professional CLI with auto-completion, and comprehensive output formats
              including text, HTML, JSON, and plumbing.
            '';
            homepage = "https://github.com/LarsArtmann/art-dupl";
            license = licenses.mit;
            mainProgram = "art-dupl";
            maintainers = [
              {
                name = "Lars Artmann";
                github = "LarsArtmann";
              }
            ];
            platforms = platforms.all;
          };
        };
    in
    flake-parts.lib.mkFlake { inherit inputs; } {
      # Inline systems: nixpkgs 26.11 dropped x86_64-darwin, which github:nix-systems/default still lists.
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      imports = [
        treefmt-nix.flakeModule
      ];

      perSystem =
        {
          config,
          pkgs,
          ...
        }:
        let
          goPkg = pkgs.go_1_27;

          # goimports and templ shell out to `go` for module/import
          # resolution. The treefmt sandbox has no network, so a go that is
          # older than go.mod's requirement cannot download the toolchain and
          # every format run dies. Wrap them so they see the same go the
          # module requires, with GOTOOLCHAIN=local (nothing to download).
          withGo127 =
            pkg: bin:
            pkgs.symlinkJoin {
              name = "${bin}-go127";
              paths = [ pkg ];
              nativeBuildInputs = [ pkgs.makeWrapper ];
              postBuild = ''
                wrapProgram "$out/bin/${bin}" \
                  --prefix PATH : ${goPkg}/bin \
                  --set GOTOOLCHAIN local
              '';
            };
        in
        {
          treefmt = {
            projectRootFile = "go.mod";
            # Generated code is machine output and must not be formatted:
            # gofumpt rewrites templ's `var x = ...` bindings inside
            # report_templ.go, making the treefmt check permanently red after
            # every `templ generate` (mirrors .golangci.yml's _templ\.go$
            # formatter exclusion).
            settings.excludes = [ "*_templ.go" ];
            programs = {
              gofumpt.enable = true;
              goimports.package = withGo127 pkgs.goimports "goimports";
              templ.package = withGo127 pkgs.templ "templ";
              nixfmt.enable = true;
            };
          };

          checks = {
            format = config.treefmt.build.check self;
            build = config.packages.default;

            # Fast vendorHash drift check: forces realization of the goModules
            # FOD. If vendorHash doesn't match go.sum, the FOD fails with a
            # clear hash mismatch error — before any Go code compiles.
            vendor-hash = pkgs.runCommand "vendor-hash" { } ''
              echo "vendor hash verified: ${config.packages.default.goModules}"
              touch $out
            '';

            test = config.packages.default.overrideAttrs (old: {
              name = "${old.pname}-test";
              nativeBuildInputs = old.nativeBuildInputs ++ [ pkgs.git ];
              doCheck = true;
              checkPhase = ''
                runHook preCheck
                go test ./...
                runHook postCheck
              '';
              installPhase = ''
                touch $out
              '';
            });

            race = config.packages.default.overrideAttrs (old: {
              name = "${old.pname}-race";
              nativeBuildInputs = old.nativeBuildInputs ++ [ pkgs.git ];
              doCheck = true;
              checkPhase = ''
                runHook preCheck
                CGO_ENABLED=1 go test -race ./...
                runHook postCheck
              '';
              installPhase = ''
                touch $out
              '';
            });

            lint = config.packages.default.overrideAttrs (old: {
              name = "${old.pname}-lint";
              nativeBuildInputs = old.nativeBuildInputs ++ [ pkgs.golangci-lint ];
              GOCACHE = "/tmp/go-build";
              GOLANGCI_LINT_CACHE = "/tmp/golangci-lint-cache";
              buildPhase = ''
                runHook preBuild
                golangci-lint run --timeout 5m ./...
                runHook postBuild
              '';
              installPhase = ''
                touch $out
              '';
            });

            fmt = pkgs.runCommand "art-dupl-fmt" { nativeBuildInputs = [ goPkg ]; } ''
              cd ${pkgs.lib.cleanSource ./.}
              test -z "$(gofmt -l .)" || (echo "Unformatted files:"; gofmt -l .; exit 1)
              touch $out
            '';

            disabled-linters = pkgs.runCommand "art-dupl-disabled-linters" { } ''
              cd ${pkgs.lib.cleanSource ./.}
              bash scripts/check-disabled-linters.sh .golangci.yml
              touch $out
            '';

            # lint-version-pinned (2026-12-17): the CI Lint job installs
            # golangci-lint through golangci-lint-action's `version:` input while
            # the `lint` check above takes it from this flake's nixpkgs. Two
            # versions disagree about which //nolint directives are in use
            # (gosec v2.30.0 flags slice reads behind `len(x) == 0` guards,
            # v2.29 does not), so the Lint lane failed nolintlint on a directive
            # the flake lane needs (CI run 50034010164). Red here means: set the
            # workflow pin to this flake's golangci-lint version.
            lint-version-pinned = pkgs.runCommand "art-dupl-lint-version-pinned" { } ''
              grep -q "version: v${pkgs.golangci-lint.version}" ${./.github/workflows/ci.yml} \
                || {
                  echo "ci.yml must pin golangci-lint v${pkgs.golangci-lint.version}, the version this flake's lint check runs."
                  echo "Fix: set the Lint job's golangci-lint-action 'version:' input to v${pkgs.golangci-lint.version}."
                  exit 1
                }
              touch $out
            '';

            # citation-sweep gate (2026-11-23, plan T6): keeps the fleet-review
            # corpus honest. The --self-test probes are hermetic (fixture tree,
            # no sibling repos) and would have caught the 2026-11-23 syntax
            # break shipped by the sweep's own author. The corpus sweep runs
            # with --skip-missing-roots: the nix sandbox has no sibling lib
            # checkouts, so cross-repo citations SKIP while every
            # art-dupl-internal citation still verifies; local runs (sibling
            # roots present) verify the cross-repo half.
            citation-sweep =
              pkgs.runCommand "art-dupl-citation-sweep" { nativeBuildInputs = [ pkgs.python3 ]; }
                ''
                  cd ${pkgs.lib.cleanSource ./.}
                  python3 scripts/citation-sweep.py --self-test
                  python3 scripts/citation-sweep.py --skip-missing-roots
                  python3 scripts/sync-review-index.py --check
                  bash scripts/check-review-screenshot.sh
                  touch $out
                '';

            # fix-rows gate (2026-12-21, plan A21a): scripts/fix-rows.py strikes
            # table rows with verdicts. Its self-test pins the rules the session
            # tool of the 2026-11-14 passes lacked: a row number must sit on
            # exactly one row (it struck the first match and over-struck seven
            # rows in pass 3), --dry-run writes nothing, and every cell carries
            # its own strike span, the grammar that survives dprint.
            fix-rows = pkgs.runCommand "art-dupl-fix-rows" { nativeBuildInputs = [ pkgs.python3 ]; } ''
              cd ${pkgs.lib.cleanSource ./.}
              python3 scripts/fix-rows.py --self-test
              touch $out
            '';

            # ledger-diff gate (2026-12-19, plan A29a): scripts/ledger-diff.sh
            # compares a -t 1 self-scan with the group hashes the self-clean
            # ledger recorded. The --self-test is hermetic: a throwaway fixture
            # scanned by the built binary, no network and no repository state.
            ledger-diff =
              pkgs.runCommand "art-dupl-ledger-diff"
                {
                  nativeBuildInputs = [
                    config.packages.default
                    pkgs.python3
                  ];
                }
                ''
                  cd ${pkgs.lib.cleanSource ./.}
                  ART_DUPL=art-dupl bash scripts/ledger-diff.sh --self-test
                  touch $out
                '';

            # Nix linters for this file (2026-12-19, plan A20a): statix finds
            # anti-patterns, deadnix finds unused bindings and arguments (the
            # vet-style pass). Both read flake.nix only and need no toolchain.
            # The first run of each found nothing, so these checks pin the
            # clean state; each was proven to fail on a planted defect.
            statix = pkgs.runCommand "art-dupl-statix" { nativeBuildInputs = [ pkgs.statix ]; } ''
              statix check ${./flake.nix}
              touch $out
            '';

            deadnix = pkgs.runCommand "art-dupl-deadnix" { nativeBuildInputs = [ pkgs.deadnix ]; } ''
              deadnix --fail ${./flake.nix}
              touch $out
            '';

            # Empty-snapshot guard, "guard C" (2026-12-19, plan A20b): every
            # docs/status/*.md needs an H1 and one content line. The real-tree
            # run belongs to the monthly docs-health pass, which needs git
            # history; this check runs the script's hermetic self-test, so the
            # guard's logic is proven on every flake check.
            docs-freshness = pkgs.runCommand "art-dupl-docs-freshness" { } ''
              cd ${pkgs.lib.cleanSource ./.}
              bash scripts/check-docs-freshness.sh --self-test
              touch $out
            '';

            # Open Graph image stamp (2026-12-20, plan A30a): the website's
            # social preview card must match the sources it was captured from.
            # Hermetic: the self-test runs on a throwaway tree, the real check
            # compares two tracked files; neither needs a browser.
            og-image = pkgs.runCommand "art-dupl-og-image" { } ''
              cd ${pkgs.lib.cleanSource ./.}
              bash scripts/og-image.sh --self-test
              bash scripts/og-image.sh
              touch $out
            '';

            # Task-boundary gate script (2026-12-21, plan A20b.5): its hermetic
            # self-test (load preflight, explicit test timeouts, mode handling).
            # The gate's own steps need Go and BuildFlow and stay out of the
            # sandbox.
            boundary-gate = pkgs.runCommand "art-dupl-boundary-gate" { } ''
              cd ${pkgs.lib.cleanSource ./.}
              bash scripts/check-boundary.sh --self-test
              touch $out
            '';

            # Mutation-scan script (2026-12-22, plan A31): its hermetic self-test
            # (the load gate, the detached worktree, a leftover mutant, the
            # summary) runs against a fixture repository and a fake tool. The
            # scan itself needs Go and the network and runs on the host, monthly.
            mutation-scan =
              pkgs.runCommand "art-dupl-mutation-scan"
                {
                  nativeBuildInputs = [
                    pkgs.git
                    pkgs.python3
                  ];
                }
                ''
                  cd ${pkgs.lib.cleanSource ./.}
                  bash scripts/mutation-scan.sh --self-test
                  touch $out
                '';

            # Corpus scale script (2026-12-21, plan A9): its hermetic self-test
            # (argument handling, sha and checkout checks, the run table). The
            # fetch and run modes need git and Go and run on the host.
            corpus-scale = pkgs.runCommand "art-dupl-corpus-scale" { } ''
              cd ${pkgs.lib.cleanSource ./.}
              bash scripts/corpus-scale.sh --self-test
              touch $out
            '';

            # actionlint gate (2026-11-24, harvested from the 2026-09-23
            # self-review item 16): 9 hand-edited workflow files had zero
            # local validation; workflow YAML/shellcheck errors now fail the
            # flake before any push. The 4 pre-existing SC2129 style findings
            # were fixed same-day (brace-grouped redirects in performance.yml
            # + auto-tag.yml).
            actionlint = pkgs.runCommand "art-dupl-actionlint" { nativeBuildInputs = [ pkgs.actionlint ]; } ''
              cd ${pkgs.lib.cleanSource ./.}
              actionlint .github/workflows/*.yml
              touch $out
            '';

            # arch-lint (TODO #40, 2026-09-23): the 2026-09-18 arch-lint break
            # only surfaced in CI. go/packages needs a Go toolchain + writable
            # module/build cache at runtime, which the sandbox DOES provide via
            # buildGoModule's env (same pattern as the `lint` check above) —
            # checkPhase runs after the default build, so stdlib export data is
            # warm. CI still runs it too (workflow pinning go1.27.1 explicitly).
            arch-lint = config.packages.default.overrideAttrs (old: {
              name = "${old.pname}-arch-lint";
              nativeBuildInputs = old.nativeBuildInputs ++ [ pkgs.go-arch-lint ];
              GOCACHE = "/tmp/go-arch-build";
              doCheck = true;
              checkPhase = ''
                runHook preCheck
                go-arch-lint check
                runHook postCheck
              '';
              installPhase = ''
                touch $out
              '';
            });

            self-test =
              pkgs.runCommand "art-dupl-self-test"
                {
                  nativeBuildInputs = [
                    config.packages.default
                    pkgs.templ
                    goPkg
                  ];
                  GOEXPERIMENT = "jsonv2";
                }
                ''
                  cp -r --no-preserve=mode ${pkgs.lib.cleanSource ./.}/* .
                  templ generate
                  # Gate = the tool's DEFAULT-threshold verdict on its own
                  # source. (Threshold 1 is a diagnostic level: since
                  # ADR-0023's nested-statement emission, ~46 genuine small
                  # pairs surface there; tracking their cleanup lives in
                  # TODO_LIST. The default-threshold promise is what users
                  # experience and what this gate enforces.)
                  output=$(art-dupl -t 5 --plumbing . 2>/dev/null) || true
                  if [ -n "$output" ]; then
                    echo "FAIL: art-dupl detected duplication in its own source at the default threshold 5:" >&2
                    echo "$output" >&2
                    exit 1
                  fi
                  echo "OK: art-dupl self-scan emits 0 lines at the default threshold 5"
                  touch $out
                '';

            sarif-validate = config.packages.default.overrideAttrs (old: {
              name = "${old.pname}-sarif-validate";
              doCheck = true;
              checkPhase = ''
                runHook preCheck
                go test -run='TestSARIF' -v ./printer/...
                runHook postCheck
              '';
              installPhase = ''
                touch $out
              '';
            });

            bench = config.packages.default.overrideAttrs (old: {
              name = "${old.pname}-bench";
              doCheck = true;
              checkPhase = ''
                runHook preCheck
                go test -run='^TestPerfRegression' -v ./syntax/...
                runHook postCheck
              '';
              installPhase = ''
                touch $out
              '';
            });

            # Allocation-regression gate: guarded suffixtree benchmarks must
            # stay within scripts/alloc-budgets.txt (allocs/op, ±1 tolerance).
            # Allocation counts are deterministic; wall time is not.
            alloc-gate = config.packages.default.overrideAttrs (old: {
              name = "${old.pname}-alloc-gate";
              doCheck = true;
              nativeBuildInputs = old.nativeBuildInputs ++ [ pkgs.gawk ];
              checkPhase = ''
                runHook preCheck
                bash scripts/check-alloc-regression.sh
                runHook postCheck
              '';
              installPhase = ''
                touch $out
              '';
            });
          };

          packages = {
            default = mkPackage pkgs { };
            art-dupl = mkPackage pkgs { };

            # The fleet daemon pre-commit gate (Q1): a static, stdlib-only
            # binary installed as the pma daemon's pre-commit hook by the
            # SystemNix module. Same module/vendor dance as the CLI (the
            # gate itself imports nothing outside the stdlib by design).
            daemon-gate = (mkPackage pkgs { subPackages = [ "scripts/daemon-gate" ]; }).overrideAttrs (old: {
              meta = (old.meta or { }) // {
                description = "Pre-commit gate that refuses to commit a broken tree (pma daemon hook)";
              };
            });
          };

          apps = {
            default = {
              type = "app";
              program = "${self.packages.${pkgs.stdenv.system}.default}/bin/art-dupl";
              meta.description = "Run art-dupl code clone detection";
            };
            art-dupl = {
              type = "app";
              program = "${self.packages.${pkgs.stdenv.system}.default}/bin/art-dupl";
              meta.description = "Run art-dupl code clone detection";
            };
          };

          devShells = {
            default = pkgs.mkShell {
              name = "art-dupl-dev";

              packages = with pkgs; [
                goPkg
                golangci-lint
                bc
                git
                gopls
                templ
              ];

              env = {
                CGO_ENABLED = 0;
                GOEXPERIMENT = "jsonv2";
                GOTOOLCHAIN = "local";
                GOWORK = "off";
                GOPRIVATE = "github.com/LarsArtmann/*";
              };

              shellHook = ''
                echo ""
                echo "art-dupl development shell"
                echo "=========================="
                echo "Go:            $(go version)"
                echo "golangci-lint: $(golangci-lint --version | head -1)"
                echo ""
              '';
            };

            ci = pkgs.mkShellNoCC {
              packages = [
                goPkg
                pkgs.golangci-lint
                pkgs.templ
              ];

              GOWORK = "off";
              GOPRIVATE = "github.com/LarsArtmann/*";
              GOEXPERIMENT = "jsonv2";
            };
          };
        };

      flake.overlays.default = final: _prev: {
        art-dupl = mkPackage final;
      };
    };
}
