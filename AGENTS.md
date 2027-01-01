# Agent instructions

- The engine lies in `secrets/example/`, its program in `secrets/example/cmd/main.go`, documents in `docs/`. No Go file goes into the root.
- Use only `github.com/openbao/openbao/sdk/v2` and `api/v2`, and what the SDK has before you write a helper.
- Every path is complete: `TestPathsComplete` has to pass. An unknown field is refused.
- Never log a sensitive value and never return it when the configuration is read.
- A standby node forwards every request that writes or calls the provider. A read, merge and write runs in a transaction or under a lock.
- Every call to the provider verifies TLS, has a time limit and a size limit for the answer, and follows no redirect.
- Each behaviour has one test against the stand-in in `standin_test.go`. Add no code without the test that fails without it.
- Before you push: `gofmt -l .` prints nothing, `go vet ./...`, `golangci-lint run ./...` and `go test -race ./...` pass.

Skills lie in `.claude/skills/`. Where a skill differs from this file, this file wins.
