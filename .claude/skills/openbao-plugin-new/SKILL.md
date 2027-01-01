---
name: openbao-plugin-new
description: Start a new OpenBao secrets or auth plugin from this template. Use when a repository was just created from the template, or when asked to write a plugin for a new provider.
---

# Start a new OpenBao plugin

The template holds one working engine, `secrets/example/`, that talks to an invented provider. A new plugin keeps the
engine's shape and replaces the provider. Work in this order; each step ends green before the next begins.

1. **Design before code.** Write down, in `docs/api.md`: the paths, each field, which fields are sensitive, what one
   issued credential is at the provider, how it ends there by itself, and what root rotation replaces. Write the
   smallest permissions of the management credential in `docs/permissions.md`. If the provider cannot end a
   credential by itself or cannot rotate the management credential, say so there; do not invent a workaround.
2. **Rename.** Follow `docs/new-plugin.md` line by line: folder, package, module path, program name, release files.
   Then `go vet ./...` and `go test -race ./...` pass unchanged: the engine still talks to the stand-in.
3. **Replace the stand-in first.** Make `standin_test.go` behave like the real provider's API: the same calls, the
   same answers for "not found", the same expiry field. Tests fail now. That is the list of work.
4. **Replace the client.** `client.go` only. Keep its guards: verified TLS, a time limit, a size limit on the answer,
   no redirect followed. Tests pass again.
5. **Adjust roles and credentials** to what the provider offers. Every new field gets a description, a test for a
   blank value, and a line in `docs/api.md`. `TestPathsComplete` stays green.
6. **Cluster and race.** `TestThreeNodes` and `go test -race ./...` pass in the hosted checks.
7. **Acceptance.** Fill `acceptance_test.go` for the real service. It runs only with `BAO_ACC=1` and a test
   credential of the smallest right, never in the hosted checks of a pull request.

`AGENTS.md` holds the rules every step must keep. Before the first release, use the skill `openbao-plugin-release`;
before each merge, `openbao-plugin-review`.

## An auth plugin

The same order. The engine lies in `auth/<name>/`, the program is `openbao-plugin-auth-<name>`, and instead of
leased credentials it has a `login` path that returns `logical.Auth` with policies, TTL and an alias from the role.
