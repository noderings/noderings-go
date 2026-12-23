# Changelog

All notable changes are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- `Client.DNSFailover`: list, get, create, update and delete DNS Failover pools (health-checked
  A, AAAA and CNAME records with failover, weighted and geo modes). The feature is in early
  access: `ListDNSPools` returns `Available: false` for organizations it is not open to. It steers
  visitors with DNS answers and is not a proxy; a change reaches most visitors within one to two
  minutes.

## [0.1.0] - 2026-11-27

### Added

- Typed client for the whole public NodeRings API: 485 operations in 69 services, generated from
  the API description, with typed enums, timestamps and 64-bit numbers.
- Retries for rate limits and, where safe, for gateway and availability errors; typed errors
  with helpers; automatic idempotency keys on creates; iterators for every paged list; wait
  helpers for virtual machines; `Client.Do` for raw requests.

[Unreleased]: https://github.com/noderings/noderings-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/noderings/noderings-go/releases/tag/v0.1.0
