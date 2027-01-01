---
name: openbao-plugin-review
description: Review of an OpenBao plugin change or of a foreign plugin. Use when reading a diff in a plugin repository, before a release, or before a plugin from someone else is proposed for install.
---

# Review an OpenBao plugin

A secrets plugin holds the provider's management credential and issues credentials from it. Read the whole diff, then take
each **failure class** below in turn. A class is closed by a test that fails without the guard, run against the
stand-in provider (`standin_test.go`), never by reading alone. The review is done when every class has a verdict:
guarded (name the test), not touched by this change, or finding.

## Failure classes

| Class | Question | Test that shows it |
| --- | --- | --- |
| Standby issues | Does every operation that writes storage or calls the provider set both forwarding flags? | Call it with the system view of a standby; the stand-in holds 0 credentials |
| Blank or unknown input | Is a field that is given but blank refused, and a misspelled field refused instead of dropped? | Write the role with `" "` and with a misspelled name; both fail |
| Partial update | Does a write with one field keep every stored field? | Set `ttl`, write another field alone, read `ttl` back |
| Lifetime | Is `ttl` capped by `max_ttl` and by the mount? Does the provider end the credential by itself at the lease end? | Ask for more than the mount allows; compare lease end and provider expiry |
| Revoke | Is "not found" success? Does a revoke fail loudly when the configuration now points at another account? | Revoke twice; change the account, then revoke an old lease |
| Rotation | Does root rotation run under one lock, keep the limits of the old credential, and leave exactly one working credential? | Two rotations at once; a read during a rotation; list the stand-in after each |
| Lost answer | What is left at the provider when it created the credential but the answer was lost? | Stand-in creates, then answers 503; list what exists |
| Late storage error | What is left when the provider succeeded and storage then failed? | Storage that fails on the second write |
| Provider client | TLS verified, time limit, size limit on the answer, no redirect followed, client reset on a config change? | Stand-in that redirects, stalls, and sends an oversized answer |
| Sensitive values | Marked sensitive, absent from read answers, logs, errors and lease data, config path seal-wrapped? | Read the config; search log, error and lease data for the value |
| Paths | Complete help, field descriptions, responses, existence check, paged list? | `TestPathsComplete` |
| Concurrency | Any shared field read without its lock? | `go test -race ./...` |
| Cluster | Does it hold with three real nodes and a change of the active node? | `TestThreeNodes` |

A finding names the file and line, the test, what is left at the provider, and the smallest repair.

## A foreign plugin

A plugin from another author sees the management credential of everything it serves. Before it is proposed: read the
whole source at one commit, pin that commit and the checksum of the built program, build it yourself or verify its
signature, run the classes above against a stand-in, and get a second reader. The operator of the server decides.
