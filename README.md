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

The release also pushes an image that holds only the Linux program, signed by the same workflow. OpenBao downloads it
by itself when its configuration names the image, pinned by the digest of the release:

```hcl
plugin "secret" "openbao-plugin-secrets-example" {
  image = "ghcr.io/<owner>/openbao-plugin-secrets-example:v0.1.0@sha256:<digest>"
}
plugin_auto_download = true
```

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

## Contributing

Run `gofmt -l .`, `go vet ./...` and `go test -race ./...`. The tests use a local stand-in for the provider. `nix develop`
gives Go and `bao`; with `BAO_TEST_BINARY=bao` the tests also run the engine on three OpenBao nodes.

## License

[Mozilla Public License 2.0](LICENSE).

Engine documentation: [API](docs/api.md), [provider permissions](docs/permissions.md) and [Start a new plugin](docs/new-plugin.md).

[ci]: https://github.com/jpe-openbao-plugin-secrets/openbao-plugin-template/actions/workflows/ci-gate.yml
[ci-badge]: https://github.com/jpe-openbao-plugin-secrets/openbao-plugin-template/actions/workflows/ci-gate.yml/badge.svg
