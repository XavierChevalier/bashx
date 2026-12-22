[Documentation](README.md) › CI

# CI

## GitHub Actions

Install the binary in one step, then run it. From the release, pinned to a
version:

<!-- x-release-please-start-version -->
```yaml
name: Tests
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Install bashx
        env:
          BASHX_VERSION: 0.9.0
        run: |
          curl -fsSL "https://github.com/XavierChevalier/bashx/releases/download/v${BASHX_VERSION}/bashx_${BASHX_VERSION}_linux_amd64.tar.gz" |
            sudo tar -xz -C /usr/local/bin bashx
      - run: bashx test --coverage=coverage --report=markdown --annotate=github
      - if: always()
        run: cat test_report.markdown >>"$GITHUB_STEP_SUMMARY"
      - run: bashx coverage report -f markdown coverage/covered.tsv >>"$GITHUB_STEP_SUMMARY"
```
<!-- x-release-please-end -->

`--annotate=github` puts each failed case on the line of its failed
assertion, in the pull request's "Files changed" tab and on the run page.
The Markdown report in the job summary gives the counts and the output; no
bot comment needed on the pull request.

Or with Go, which GitHub's runners have:

<!-- x-release-please-start-version -->
```yaml
      - run: go install github.com/XavierChevalier/bashx/cmd/bashx@v0.9.0
      - run: bashx test
```
<!-- x-release-please-end -->

Pin a version, not `latest`, so a new release cannot change your CI by itself.

`CI` being set turns the live status line off; the output stays plain.

## Shards

A slow suite splits over several runners. Each shard runs about the same
amount of work, balanced on recorded durations:

```bash
bashx test --record-durations=.bashx/durations.tsv   # once in a while, commit the file
```

<!-- x-release-please-start-version -->
```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    strategy:
      matrix:
        shard: [1, 2, 3]
    steps:
      - uses: actions/checkout@v4
      - run: go install github.com/XavierChevalier/bashx/cmd/bashx@v0.9.0  # or download it
      - run: bashx test --shard=${{ matrix.shard }}/3 --coverage=coverage
      - uses: actions/upload-artifact@v4
        with:
          name: coverage-${{ matrix.shard }}
          path: coverage/covered.tsv

  coverage:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: go install github.com/XavierChevalier/bashx/cmd/bashx@v0.9.0
      - uses: actions/download-artifact@v4
      - run: bashx coverage report coverage-*/covered.tsv
```
<!-- x-release-please-end -->

Every file runs in exactly one shard, whatever the durations file says. A
stale or missing file only costs balance (an unknown file weighs one second).

## Mutation testing in CI

A mutation run costs one test run per mutant: on a pull request, run it on the
changed lines only, and gate on their score:

```yaml
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0  # --since compares with the commit the branch started from
      - run: bashx mutate --since=origin/${{ github.base_ref }} -s 80 >>"$GITHUB_STEP_SUMMARY"
```

A changed script without tests is named on stderr and left out. Run whole
scripts on a schedule.

The report is Markdown, so it renders as is in the job summary or a PR
comment.

---

Previous: [Mutation testing](mutation-testing.md) · Next: [Command line](cli.md)
