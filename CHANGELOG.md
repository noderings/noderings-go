# Changelog

All notable changes are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Domain registration: `DomainSearch`, `DomainOrder`, `RegisteredDomain` and `DomainContact`
  services (`/v1/registrar/...`), from the refreshed API description. Registrar
  administration endpoints are staff-only and left out.
- `WaitForDomainOrder` and `DomainOrderFinal`; `WaitOptions.MaxInterval` for helpers that back off.
- `Error.Metadata` reads a value of the error's ErrorInfo detail, such as `portal_url`.
- Also new in the API description: blog subscriptions, public platform stats,
  `User.ReauthenticateUser`, and DNS zone delegation issue fields.

## [0.1.0] - 2026-11-27

### Added

- Typed client for the whole public NodeRings API: 485 operations in 69 services, generated from
  the API description, with typed enums, timestamps and 64-bit numbers.
- Retries for rate limits and, where safe, for gateway and availability errors; typed errors
  with helpers; automatic idempotency keys on creates; iterators for every paged list; wait
  helpers for virtual machines; `Client.Do` for raw requests.

[Unreleased]: https://github.com/noderings/noderings-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/noderings/noderings-go/releases/tag/v0.1.0
