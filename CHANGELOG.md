# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).

## Unreleased

## 3.0.0 - 2026-12-18

### Changed

- **BREAKING:** The module is now `github.com/arkEcosystem/go-client/v3`, so imports change to `github.com/arkEcosystem/go-client/v3/client`
- **BREAKING:** `TransactionsService.Create` returns `*GetCreateTransaction` instead of `*CreateTransaction`
- **BREAKING:** `SendRequest` returns `*url.Error` values as-is instead of re-parsing their URL
- Add a `go.mod` file, requiring Go 1.26

### Fixed

- Serialize `FromTo.To` as `to` instead of `from`
- Test helpers are no longer compiled into the package, which no longer imports `testing`

## 1.1.0 - 2020-02-11

### Added

- Implement `bridgechains/*` endpoints
- Implement `businesses/*` endpoints
- Implement `locks/*` endpoints
- Implement `rounds/*` endpoints
- Implement `wallets/{id}/locks` endpoint

## 0.1.1 - 2018-12-13

### Fixed

- Usage of search endpoints
- Pagination data structs

## 0.1.0 - 2018-07-18

- Initial Release
