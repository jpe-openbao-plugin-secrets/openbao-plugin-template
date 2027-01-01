# Start a new plugin

The template holds one working engine, `secrets/example/`. Work in this order; each step ends with `go vet ./...` and
`go test -race ./...` green.

## 1. Rename

For a secrets plugin named `<name>`:

| What | From | To |
| --- | --- | --- |
| Folder and package | `secrets/example`, `package example` | `secrets/<name>`, `package <name>` |
| Module path in `go.mod` and imports | `github.com/jpe-openbao-plugin-secrets/openbao-plugin-template` | the new repository |
| Program in `.config/goreleaser.yml`, `.gitignore`, `cluster_test.go`, `README.md` | `openbao-plugin-secrets-example` | `openbao-plugin-secrets-<name>` |
| Program in `Containerfile`, image in `.config/goreleaser.yml` | `ghcr.io/jpe-openbao-plugin-secrets/...-example` | `ghcr.io/<owner>/...-<name>` |
| Build paths in `.config/goreleaser.yml` | `./secrets/example/cmd`, `secrets/example.version` | the new folder |
| Operation prefix and secret type in the `path_*.go` files | `example`, `example_key` | `<name>`, `<name>_key` |
| Variables in `acceptance_test.go` | `EXAMPLE_` | `<NAME>_` |

The tests still pass: the engine still talks to the stand-in.

## 2. Replace the provider

1. `docs/api.md` and `docs/permissions.md`: write the paths, the fields, and the smallest grant of the management key first.
2. `secrets/<name>/standin_test.go`: make the stand-in answer like the real provider. The tests that fail are the work list.
3. `secrets/<name>/client.go`: the calls of the real provider. Keep the time limit, the size limit and the refusal of redirects.
4. `path_roles.go` and `path_creds.go`: the fields the provider offers. Each new field gets a description and a test.
5. `acceptance_test.go`: the check that an issued key works at the real provider and stops working after the revoke.

A provider that cannot end a key by itself, or cannot make a management key through its API, changes the design: say so in
`docs/api.md` and leave out `config/rotate-root` rather than imitate it.

## 3. Before the first release

- The hosted checks are green, with `TestThreeNodes` and `TestPathsComplete` in the log.
- One acceptance run against the real service, with a test key of the smallest grant.
- A second reader has read the whole change.
