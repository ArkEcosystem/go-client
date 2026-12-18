# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](http://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic Versioning](http://semver.org/spec/v2.0.0.html).

## Unreleased

### Changed

- `CreateTransactionRequest.Transactions` takes signed transactions of any type, such as a go-crypto `*Transaction`, and sends them unchanged, so `Transactions.Create` can post transactions a node accepts. Code passing `[]Transaction` needs updating

### Fixed

- Passing a nil `*Pagination` sends no pagination parameters instead of panicking
- Requests are sent with the given context, so cancelling it cancels a request in flight

### Removed

- The unused `FromTo` struct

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
