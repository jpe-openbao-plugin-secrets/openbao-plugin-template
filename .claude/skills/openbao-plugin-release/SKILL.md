---
name: openbao-plugin-release
description: Release gate for an OpenBao plugin. Use before a feat or fix commit merges, when a release request is open, or when checking a published release.
---

# Release an OpenBao plugin

release-please opens one release request (`chore(main): release X.Y.Z`) and keeps it up to date. Its merge publishes
the tag and the signed files, and automation may merge it without asking (in this organization once it is four hours
old). So the **release gate** comes before the merge of the first `feat:` or `fix:` commit, and a label holds the
request meanwhile.

A major version (`X.0.0`) is released only on the explicit instruction of the operator, the person who owns the
repository. Automation never merges one. A breaking change stops the work: ask the operator.

## 1. Hold the release request

Put the label `human:review` on the open release request before a `feat:` or `fix:` commit merges:

```sh
gh pr edit <number> --add-label human:review
```

If no release request is open yet, label the one release-please opens after your merge, in the same hour.

Done when `gh pr view <number> --json labels` shows `human:review`.

## 2. Pass the release gate

Every point holds for the exact commit the release request will tag. A skipped test is not a pass.

1. **Race tests.** The hosted checks ran `go test -race ./...` and it passed.
2. **Three nodes.** The log of that run shows `--- PASS: TestThreeNodes`.
3. **Real service.** One acceptance run against the real provider passed, with a management login that holds only the
   permissions `docs/permissions.md` names: `BAO_ACC=1 go test ./<type>/<name>/ -run TestAcceptance -v`. The test removes
   everything it issues. Write the date, the commit and the result into the release request.
4. **Second reader.** Someone other than the author read the whole diff since the last tag: `git diff <last tag>..HEAD`.
5. **Release build.** The last pull request that changed `.config/goreleaser.yml`, `.github/workflows/release.yml` or
   `go.mod` passed the check `Build without a release`.

Done when all five are written into the release request as a comment, each with its run link or commit.

## 3. Release

Remove the label: `gh pr edit <number> --remove-label human:review`. Automation merges the request and the `Release`
workflow publishes.

Done when `gh release view vX.Y.Z --json isDraft,assets` shows `isDraft: false` and these files: one program per
platform, `checksums.txt`, `checksums.txt.sigstore.json` and one SBOM per program; and when
`docker buildx imagetools inspect ghcr.io/<owner>/<program>:vX.Y.Z` lists `linux/amd64` and `linux/arm64`.

## 4. Check the published files

Run the two commands under "Installation" in `README.md` on a fresh download. Done when the signature is verified
for this repository's release workflow and every checksum matches.

Registering the plugin on a server is the server operator's step. `README.md` holds it: registration by SHA-256, never
by name alone.
