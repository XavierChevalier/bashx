[Documentation](README.md) › Troubleshooting

# Troubleshooting

## Installation

**`bashx: command not found`**
The directory holding the `bashx` binary is not on your `PATH`. Check with
`echo "${PATH}"`, then add it, e.g. `export PATH="${HOME}/.local/bin:${PATH}"`
in `~/.bashrc` (after `go install`: `$(go env GOPATH)/bin`). See
[Installation](installation.md#install).

**`cannot execute binary file: Exec format error`**
The binary is for another platform: download the archive `uname -s` and
`uname -m` name (`…_linux_arm64.tar.gz` on an ARM Linux, `…_darwin_arm64.tar.gz`
on Apple silicon).

**`EPOCHREALTIME: unbound variable`, `declare: -A: invalid option`, `mapfile: command not found`**
Bash is older than 5.0 (macOS ships 3.2). Install a recent bash and make sure
it comes first on the `PATH`: [macOS](installation.md#requirements).

**A test file run alone fails with `bashx: command not found` on its first line**
`source "${BASHX_LIB:-$(bashx lib)}/bashx.sh"` needs `bashx` on the `PATH`
when `BASHX_LIB` is not set. Either install it on the `PATH`, or run
`BASHX_LIB=/path/to/bashx/lib bash my.test.sh`, or run it through
`bashx test path/to/dir`.

**`bashx: cannot write the test API to the cache`**
`bashx` writes `bashx.sh` to `~/.cache/bashx` (or `XDG_CACHE_HOME`) before it
runs tests. Make that directory writable, point `XDG_CACHE_HOME` elsewhere,
or set `BASHX_LIB` to a copy of bashx's `lib/`.

## bashx test

**`No test files (*.test.sh) under …`**
The runner only picks files named `*.test.sh`. Rename `test_foo.sh` to
`foo.test.sh`. Files under `.git`, `node_modules`, `venv`, `.venv`, `.cache`
and `.bashx` are ignored, and so are nested git repositories: a directory
with its own `.git` (a submodule, a clone) is a separate project. Run
`bashx test <that directory>` to test it.

**`✗ N test_* function(s) never ran: end the file with test::main`**
The file defines cases but nothing ran them. `bashx.sh` runs them by itself
only when the script bash runs sources it outside any function; otherwise
add `test::main` as the file's last line. A line that is exactly `test::main`
anywhere in the file (in a heredoc too) also turns this off.

**A case fails with no assertion message**
A command failed before any assertion, and errexit ended the case. Its error
went to stderr, which is shown under the case's `✗` line.
Typical causes: an unset variable (`set -u`), `((n++))` with `n=0`, a
`grep` that found nothing.

**`✗ the case exited 0 before its end: what follows never ran`**
The code under test called `exit 0` (or `exec`) in the case's own shell, which
ended the case before its remaining checks. Give it a shell of its own:
`capture main --help`, then check `${STATUS}` and `${STDOUT}`; or `(main)`.

**A function under test goes on after a failed check**
Bash ignores errexit in anything called from `if`, `while`, `!`, `||` or
`&&`, so a check that relies on errexit does not stop the function there.
Make the check explicit: `validate "$@" || return`. See
[bash pitfalls](writing-tests.md#bash-pitfalls-that-tests-meet).

**`⏱️ TIMEOUT after 60s: killed …`**
The file ran past its deadline. Either a test waits for something that never
comes (stdin is closed: a `read` gets end of file; a server that never
answers…), or the file is just slow: raise the deadline with
`--timeout=300` or `BASHX_TIMEOUT=300`.

**A passing case printed something, and it does not show**
The output of a case is shown only when it fails or is skipped. Run with
`bashx test -v` (or `BASHX_VERBOSE=1 bash x.test.sh`) to see it always.

**The file passes alone but fails under `bashx test`**
Under the runner the file starts from its own directory, has no stdin, and
runs next to other files. Check for paths relative to where you used to run
it, a `read` from the terminal, or two files writing the same fixed path
(use `test::tmp_dir`). `--jobs=1` tells whether parallelism is the cause.

**The live status line garbles the CI log**
It turns off when `CI` is set or the output is not a terminal; set
`BASHX_PLAIN_OUTPUT=1` to force it off.

## Coverage

**`covered=0 coverable=0`**
No script was found under the root. Coverage counts the `*.sh` files git
tracks or would track (not ignored), minus tests and `fixtures/`. Check the
root (`-r`), and that the scripts end in `.sh`.

**A script the tests run shows 0 covered lines**
It is not traced if it is started by another shell (`sh script.sh`, a
`#!/bin/sh` shebang), with a cleared environment (`env -i`), or from outside
the root. Run bash scripts with bash.

**Lines I would count are ignored**
Only the first line of a multi-line command counts, and structural lines
(`then`, `fi`, `}`…) never do. This is on purpose: see
[what is measured](coverage.md#what-is-measured).

## Mutation testing

**`error: bashx mutate runs inside a git repository`**
Run `git init` (no commit needed: untracked files are copied too, ignored
ones are not).

**`error: <test> fails before any mutation (exit 1): fix it first`**
The tests must pass on the unchanged code. Run them with `bashx test` and
fix them first. Under `bashx mutate`, they run from a copy of the project:
a test that reads a file outside the project, or an ignored file, can pass
in place and fail there.

**`error: no test for lib/x.sh: pass -t <test>`**
No `lib/x.test.sh` or `lib/x.*.test.sh` next to the script. Name the tests
that cover it with `-t`.

**Many `timeout` results**
A mutant made a loop endless, and the deadline killed it: that counts as
killed. If the run is slow because of them, lower the deadline with `-T`.

**A survivor I cannot kill**
It may be an equivalent mutant: the change cannot be observed. Mark the line
`# bashx-disable-line <operator> -- <reason>` (see
[leaving a line out](mutation-testing.md#leaving-a-line-out)), or for a whole
script in [`.bashx.yaml`](mutation-testing.md#bashxyaml). Check first
whether the code can be simpler: see
[reading survivors](mutation-testing.md#reading-survivors).

**It takes too long**
Each mutant runs the tests once. Count first (`-n`), restrict operators
(`-o rel,logic`), sample (`-m 100`), and make the script's own tests fast:
they are the ones that run.

---

Previous: [How it works](how-it-works.md) · [Back to the index](README.md)
