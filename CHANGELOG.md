# Changelog

Every release is listed here, newest first. From 0.1.0 on, this file is
written by the release workflow from the commit messages: see
[CONTRIBUTING.md](CONTRIBUTING.md#releases).

## [0.9.0](https://github.com/XavierChevalier/bashx/compare/v0.8.0...v0.9.0) (2026-12-22)


### Features

* bashx mutate --since=&lt;ref&gt; runs only the lines a branch changed ([#32](https://github.com/XavierChevalier/bashx/issues/32)) ([11be3ba](https://github.com/XavierChevalier/bashx/commit/11be3bab6785e59945aaf0526d5f56ecab73a9a6))
* bashx test runs the files and directories given ([#30](https://github.com/XavierChevalier/bashx/issues/30)) ([a8b1183](https://github.com/XavierChevalier/bashx/commit/a8b1183ea2114fc3b0c9f463b4ce4a1f13da151b))


### Performance

* **mutate:** a mutant stops at its first failed case, and the jobs share one queue ([#31](https://github.com/XavierChevalier/bashx/issues/31)) ([4615ae4](https://github.com/XavierChevalier/bashx/commit/4615ae4f3f46765aaa058770fa5a211e4ce4b560))

## [0.8.0](https://github.com/XavierChevalier/bashx/compare/v0.7.1...v0.8.0) (2026-12-22)


### ⚠ BREAKING CHANGES

* a case that ends on an `exit 0` of the code under test now fails: run that code with capture, or in a ( ). bashx test exits 1 when --filter matches no case (not with --shard).

### Bug Fixes

* a case that exits 0 before its end fails, and so does a filter that matches nothing ([#29](https://github.com/XavierChevalier/bashx/issues/29)) ([76fdb9b](https://github.com/XavierChevalier/bashx/commit/76fdb9b7c60e29f946af4679f823a995742238fc))

## [0.7.1](https://github.com/XavierChevalier/bashx/compare/v0.7.0...v0.7.1) (2026-12-22)


### Performance

* a case costs 2 ms instead of 14, and hides none of the file's variables ([#27](https://github.com/XavierChevalier/bashx/issues/27)) ([2d2e23a](https://github.com/XavierChevalier/bashx/commit/2d2e23a92ace18556f689e97679d392417507b7b))

## [0.7.0](https://github.com/XavierChevalier/bashx/compare/v0.6.0...v0.7.0) (2026-12-06)


### ⚠ BREAKING CHANGES

* a bare "# no-mutate" (no reason) now leaves out nothing and stops the run: write "# no-mutate: <why>", or better "# bashx-disable-line <operator> -- <why>".

### Features

* bashx-disable-line comments leave an operator out on one line, with a reason ([#25](https://github.com/XavierChevalier/bashx/issues/25)) ([15511f9](https://github.com/XavierChevalier/bashx/commit/15511f92ec87520662d4a39f320e384e373e39de))

## [0.6.0](https://github.com/XavierChevalier/bashx/compare/v0.5.1...v0.6.0) (2026-12-05)


### ⚠ BREAKING CHANGES

* a bare "# no-mutate" (no reason) now leaves out nothing and stops the run: write "# no-mutate: <why>", or better "# bashx-disable-line <operator> -- <why>".

### Features

* .bashx.yaml turns mutation operators off on some scripts ([#23](https://github.com/XavierChevalier/bashx/issues/23)) ([ce08bb5](https://github.com/XavierChevalier/bashx/commit/ce08bb5f1ac2c8fa05c53d5cf8184b61e168766b))

## [0.5.1](https://github.com/XavierChevalier/bashx/compare/v0.5.0...v0.5.1) (2026-12-03)


### Bug Fixes

* **ci:** merge a release pull request that release-please left unchanged ([02664f5](https://github.com/XavierChevalier/bashx/commit/02664f58bd61e65341d777d67e374743c13328d9))

## [0.5.0](https://github.com/XavierChevalier/bashx/compare/v0.4.0...v0.5.0) (2026-12-03)


### Features

* run the test_* cases without test::main at the end of the file ([#16](https://github.com/XavierChevalier/bashx/issues/16)) ([1086e7e](https://github.com/XavierChevalier/bashx/commit/1086e7efcfaac11951d6614e767b03f86e707873))

## [0.4.0](https://github.com/XavierChevalier/bashx/compare/v0.3.0...v0.4.0) (2026-12-01)


### Features

* --annotate=github prints a GitHub Actions error per failed case ([1a5b585](https://github.com/XavierChevalier/bashx/commit/1a5b5850db1a4850ea3d6ddd69ca7ba9607a0d10))


### Documentation

* the CI install snippet downloads the released archive ([e566c91](https://github.com/XavierChevalier/bashx/commit/e566c912a2556b9a89034f0dbe66c046535293c2))

## [0.3.0](https://github.com/XavierChevalier/bashx/compare/v0.2.0...v0.3.0) (2026-11-30)


### ⚠ BREAKING CHANGES

* there is no bin/bashx any more: install the binary (go install github.com/XavierChevalier/bashx/cmd/bashx@vX.Y.Z, or the release archive bashx_<version>_<os>_<arch>.tar.gz, checked with checksums.txt). Vendoring bashx as a submodule no longer gives a runnable command; set BASHX_LIB to a copy of lib/ to give tests another test API.
* bashx needs its binary: Go to build it, or network access to download it, or the release archive. perl, GNU timeout, shuf and realpath are no longer needed. bash lib/runner.sh and the other lib/*.sh commands no longer exist: use the bashx binary.

### Features

* run bashx test, coverage and mutate from a Go binary ([3f46607](https://github.com/XavierChevalier/bashx/commit/3f46607c8736724b2009b0446513d035d44b5c31))
* ship bashx as one binary, with the test API inside ([9270032](https://github.com/XavierChevalier/bashx/commit/9270032bfde71009647f54d0b7311fa72494d29d))


### Bug Fixes

* give test files the logical working directory ([965f795](https://github.com/XavierChevalier/bashx/commit/965f7955a5453de97a645f1dd11ef835fbe47d1d))
* **mutate:** round the tests' unmutated time up ([29adfe6](https://github.com/XavierChevalier/bashx/commit/29adfe613593962e5ec00875f6929e7e597166f0))

## [0.2.0](https://github.com/XavierChevalier/bashx/compare/v0.1.1...v0.2.0) (2026-11-26)


### ⚠ BREAKING CHANGES

* what a passing case prints is no longer shown (set BASHX_VERBOSE to see it), and a case's stdin is /dev/null.

### Features

* an optional message for assert ([a3748fe](https://github.com/XavierChevalier/bashx/commit/a3748fe88675ca8bad9e8674cbe84664dd054f34))
* one entry per case in the reports, with the output of failed ones ([6cee535](https://github.com/XavierChevalier/bashx/commit/6cee535ff583408778364a72e96bf646a61281b5))
* one entry per case in the reports, with the output of failed ones ([0b03691](https://github.com/XavierChevalier/bashx/commit/0b0369166fc56992a0afde159295f2bb71c0151e))
* **runner:** --filter and -v ([278e736](https://github.com/XavierChevalier/bashx/commit/278e736b16a3dd57b34c8b1e1f1d1a5ac0bd2182))
* test_* cases, test::main, assert, capture, mock, tables and hooks ([1f6dffe](https://github.com/XavierChevalier/bashx/commit/1f6dffe4b7692ef199ad25e859c5b4951cb927f9))


### Documentation

* **proposals:** capture through $( ), which keeps the status on bash 5.0 ([b0b6cf1](https://github.com/XavierChevalier/bashx/commit/b0b6cf140690584aa2247694b50ea94bd6e23b11))
* **proposals:** end test files with test::main, not the EXIT trap ([c5c38bb](https://github.com/XavierChevalier/bashx/commit/c5c38bba2aff9a5aadd52811e9862ed4fb8c968e))
* **proposals:** run capture's command inside an || list for bash 5.0 ([dc6f250](https://github.com/XavierChevalier/bashx/commit/dc6f250ba77cf72c2eafdfa8028c12e68eb4b379))
* propose a v2 test-writing API, with a working spike ([8117998](https://github.com/XavierChevalier/bashx/commit/8117998186bfd27eefac6af91f8c9bcceedef241))
* write tests with test_* functions, assert, capture and mock ([310a26b](https://github.com/XavierChevalier/bashx/commit/310a26bf2cbfde933a9ac09432cc660d6b967bb6))

## [0.1.1](https://github.com/XavierChevalier/bashx/compare/v0.1.0...v0.1.1) (2026-11-20)


### Bug Fixes

* automated releases and wider CI; a vendored bashx stays out of the project's tests and coverage ([d1386b2](https://github.com/XavierChevalier/bashx/commit/d1386b29608978a311fe68361c4a5c47c944a701))
* **coverage:** leave a vendored bashx out of the project's score ([67d5dd4](https://github.com/XavierChevalier/bashx/commit/67d5dd4a6704adab616badadc8a679c78465def2))
* **coverage:** normalise the root like the trace paths (macOS TMPDIR ends in /) ([9e3739f](https://github.com/XavierChevalier/bashx/commit/9e3739ff5cfbf4ff13301c2b8a6e6d597940bd37))
* portable awk, tar and paths for busybox (Alpine) and macOS ([f1103d5](https://github.com/XavierChevalier/bashx/commit/f1103d525a116b3020e3d68ac0443fd7b0cc5bfc))
* **runner:** clean up leaked processes on bash 5.0 and 5.1 ([bffd8f8](https://github.com/XavierChevalier/bashx/commit/bffd8f8e928dc8273b4cffbad1298496e774a11e))
* **runner:** leave nested git repositories out; keep tests out of release archives ([2ad407d](https://github.com/XavierChevalier/bashx/commit/2ad407d588c08a474798e05f02085fe0e299502c))


### Documentation

* nested repositories and vendored bashx in test runs and coverage ([38533be](https://github.com/XavierChevalier/bashx/commit/38533be87b8f10debcfa5340a36d4fd9e62995f2))

## [0.1.0](https://github.com/XavierChevalier/bashx/releases/tag/v0.1.0) (2026-11-20)

First release.

### Features

- `bashx.sh`: test API (`test::run`, assertions, `test::skip`, mocks, tmp dirs);
  every case isolated in a subshell with errexit on.
- `bashx test`: parallel runner with per-file deadlines, process-group cleanup,
  `@requires`, kinds, CI shards balanced on durations, Markdown / JSON / JUnit
  reports.
- `bashx test --coverage` and `bashx coverage report`: line coverage of the
  project's scripts; `-f uncovered` lists the lines no test ran.
- `bashx mutate`: mutation testing with 29 operators, pairs (`-k 2`),
  sampling, minimum score, `# no-mutate: <reason>`.

### Documentation

- Installation, getting started, writing tests, running tests, coverage,
  mutation testing, CI, command line reference, API, how it works,
  troubleshooting.
