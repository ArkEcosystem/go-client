# Ark Go - Client

<p align="center">
	<img src="https://github.com/ArkEcosystem/go-client/blob/master/banner.png" />
</p>

> A simple Go API client for the Ark Blockchain.

[![Build Status](https://github.com/ArkEcosystem/go-client/actions/workflows/test.yml/badge.svg)](https://github.com/ArkEcosystem/go-client/actions/workflows/test.yml)
[![Codecov](https://badgen.now.sh/codecov/c/github/arkecosystem/go-client)](https://codecov.io/gh/arkecosystem/go-client)
[![Latest Version](https://badgen.now.sh/github/release/ArkEcosystem/go-client)](https://github.com/ArkEcosystem/go-client/releases)
[![License: MIT](https://badgen.now.sh/badge/license/MIT/green)](https://opensource.org/licenses/MIT)

> Lead Maintainer: [Brian Faust](https://github.com/faustbrian)

## Documentation

You can find installation instructions and detailed instructions on how to use this package at the [dedicated documentation site](https://docs.ark.io/sdk/clients/usage.html).

## Releases

Go has no package registry to publish to. A release is a git tag, which the [Go module proxy](https://proxy.golang.org) picks up on its own.

1. Move the `Unreleased` entries in `CHANGELOG.md` under a heading for the new version, e.g. `## 1.2.0 - 2026-12-17`.
2. Open a PR into `master` titled with the version, e.g. `release: 1.2.0`, and merge it.
3. [Draft a new release](https://github.com/ArkEcosystem/go-client/releases/new) targeting `master`, with a new tag named after the version **with a `v` prefix**, e.g. `v1.2.0`.

Go only treats [tags that start with `v`](https://go.dev/ref/mod#versions) as versions. The tags up to `2.0.0` don't have it, so Go ignores them and falls back to a [pseudo-version](https://go.dev/ref/mod#pseudo-versions) such as `v0.0.0-20201123113143-345d297f3c14`.

To check that a release was picked up, request it by version, which also makes the proxy fetch it straight away:

```sh
go list -m github.com/arkEcosystem/go-client@v1.2.0
```

### Major versions

From `v2` onwards, the [package's name in `go.mod` must include the major version](https://go.dev/ref/mod#major-version-suffixes). For example, `v3.0.0` must be released as:

```text
module github.com/arkEcosystem/go-client/v3
```

Before tagging a new major version:

1. Set the `/vN` suffix on the `module` line in `go.mod` to the new major version, replacing any existing suffix, e.g. `/v2` for `v2.0.0` and `/v3` (not `/v2/v3`) for `v3.0.0`.
2. Update any import paths in the code and docs to match.

Go rejects a `v2` or higher tag if the name does not match. Users then upgrade by changing their imports to the new name, e.g. `github.com/arkEcosystem/go-client/v3/client`.

## Security

If you discover a security vulnerability within this package, please send an e-mail to security@ark.io. All security vulnerabilities will be promptly addressed.

## Credits

This project exists thanks to all the people who [contribute](../../contributors).

## License

[MIT](LICENSE) © [ARK Ecosystem](https://ark.io)
