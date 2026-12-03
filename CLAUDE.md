# bashx: rules for agents

How to build and test: [CONTRIBUTING.md](CONTRIBUTING.md).

## bashx and bashq

bashx stands alone: it knows nothing of the projects that use it. Its one
sibling is [XavierChevalier/bashq](https://github.com/XavierChevalier/bashq),
the quality gate of the same kind of bash, which lints test files written
with this API.

Whatever you are asked to change here, think about bashq too and say in your
answer whether a bashq pull request follows:

1. **bashx**: the pull request with the change. When it breaks something
   (`feat!`, `BREAKING CHANGE:`), its body says what users must change.
2. **bashq**, when the change affects what bashq checks: a new word of the
   API, a new convention for test files, a function bashq would now call
   unused. Run `bashq check` on a test file written the new way; when bashq
   is wrong about it, a bashq pull request.
