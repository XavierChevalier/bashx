# bashx: rules for agents

How to build and test: [CONTRIBUTING.md](CONTRIBUTING.md).

## A change is done when jeeves.tech runs it

bashx has one known user besides itself:
[XavierChevalier/jeeves.tech](https://github.com/XavierChevalier/jeeves.tech)
runs its tests with it (CI and the claude-code and gitea-runner images, all
pinned to one `BASHX_VERSION` + `BASHX_SHA256`). Its sibling
[XavierChevalier/bashq](https://github.com/XavierChevalier/bashq) lints the
same bash, test files written with this API included.

Whatever you are asked to change here, also think about the two other
repositories and say in your answer which pull requests follow:

1. **bashx**: the pull request with the change. When it breaks something
   (`feat!`, `BREAKING CHANGE:`), its body says what jeeves.tech must change.
2. **bashq**, when the change affects what bashq checks: a new word of the
   API, a new convention for test files, a function bashq would now call
   unused. Check with `bashq check` on a test file written the new way; when
   bashq is wrong about it, a bashq pull request.
3. **jeeves.tech**, once the release exists (merging the bashx pull request
   updates the release-please pull request `chore: release X.Y.Z`; merging
   that one publishes vX.Y.Z and its binaries): a pull request from
   `origin/main` that runs `just bump-tool bashx X.Y.Z` (version and SHA256
   in every pin) and adapts jeeves.tech to the change in the same pull
   request: breaking changes from the CHANGELOG, test files, the testing
   rules of its `AGENTS.md`. `just test` and `just lint-bash` pass.

Until the release is published, open no jeeves.tech pull request (the SHA256
does not exist yet): say it is the next step, with the version it will be.
For a breaking change, write the jeeves.tech adaptation while the bashx
pull request is open, so the bump only has to add the pin.
