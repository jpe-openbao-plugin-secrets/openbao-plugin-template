# openbao-plugin-template

Template for new OpenBao secrets and auth plugins.

[![CI][ci-badge]][ci]
[![License](https://img.shields.io/badge/license-MPL--2.0-blue)](LICENSE)

It holds one small, complete secrets engine, `secrets/example/`, that issues short-lived API keys of an invented provider.
A new plugin keeps the engine's shape and replaces the provider.

## Installation

There is nothing to install. This repository is a template, not a plugin.

A plugin made from it releases the program for Linux, macOS and Windows, a list of SHA-256 checksums signed by the release
workflow, and an SBOM per file. Its users check the signature and then the file:

```sh
cosign verify-blob --bundle checksums.txt.sigstore.json \
  --certificate-identity https://github.com/<owner>/<repository>/.github/workflows/release.yml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
sha256sum --ignore-missing -c checksums.txt
```

They copy the program into the plugin directory of OpenBao, register it by its SHA-256 and mount it:

```sh
bao plugin register -sha256="$(sha256sum openbao-plugin-secrets-example | cut -d' ' -f1)" \
  secret openbao-plugin-secrets-example
bao secrets enable -path=example -max-lease-ttl=24h openbao-plugin-secrets-example
```

### Upgrade

Read the release notes, and check the signature and the file as for an installation. Then give the new program its own file name
in the plugin directory, register it with its version, and point the mount at that version:

```sh
version="v<version>"
install -m 0755 openbao-plugin-secrets-example "<plugin directory>/openbao-plugin-secrets-example-$version"
bao plugin register -sha256="$(sha256sum openbao-plugin-secrets-example | cut -d' ' -f1)" \
  -command="openbao-plugin-secrets-example-$version" -version="$version" secret openbao-plugin-secrets-example
bao secrets tune -plugin-version="$version" example
bao plugin reload -plugin openbao-plugin-secrets-example
bao secrets list -detailed
```

`-version` has to be the version that the program reports, or OpenBao refuses the registration. The mount changes to the new
program with the reload, and the list then shows the same version twice. The configuration, the roles and the leases stay.

With several OpenBao nodes, copy the program to the plugin directory of every node before you register it, and run the reload on
every node. See the OpenBao guide [Upgrading plugins](https://openbao.org/docs/guides/upgrade/plugins/).

## Usage

Select **Use this template** on GitHub to create the repository of a new plugin, then follow [Start a new plugin](docs/new-plugin.md).

The example engine, once mounted:

```sh
bao write example/config address=https://provider.example management_key=-
bao write example/roles/agent scope=read ttl=8h
bao read example/creds/agent
bao write -f example/config/rotate-root
```

| Path | Operations | Result |
| --- | --- | --- |
| `config` | read, write, delete | The provider's address and the management key; reading shows only a short fingerprint of the key |
| `config/rotate-root` | write | A new management key that only the engine knows; the old one is deleted |
| `roles` | list | Names of the roles |
| `roles/<name>` | read, write, delete | `scope`: what one key may do; `ttl`: its life, 1 hour by default |
| `creds/<name>` | read | A new API key as a lease that cannot be renewed; the end of the lease deletes the key |

The provider gets an expiry with every key, so a key ends there even when OpenBao cannot delete it. The maximum lease time of
the mount shortens it when that is less than the `ttl` of the role. A field with an unknown name is refused.

End all leases before `config` moves to another account, because the engine deletes keys with the management key in `config`.

### Policy of a caller

A caller needs `read` on the one role it uses, and nothing else of this engine:

```hcl
path "example/creds/agent" {
  capabilities = ["read"]
}
```

Give the right to write `config` and `roles/*` to administrators only.

## Contributing

Run `gofmt -l .`, `go vet ./...`, `golangci-lint run ./...` and `go test -race ./...`. The tests use a local stand-in
for the provider. `nix develop` gives Go, the linter and `bao`; with `BAO_TEST_BINARY=bao` the tests also run the engine on three OpenBao nodes.

## License

[Mozilla Public License 2.0](LICENSE).

Engine documentation: [API](docs/api.md), [provider permissions](docs/permissions.md) and [Start a new plugin](docs/new-plugin.md).

[ci]: https://github.com/jpe-openbao-plugin-secrets/openbao-plugin-template/actions/workflows/ci-gate.yml
[ci-badge]: https://github.com/jpe-openbao-plugin-secrets/openbao-plugin-template/actions/workflows/ci-gate.yml/badge.svg
