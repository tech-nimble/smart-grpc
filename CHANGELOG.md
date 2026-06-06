# Changelog

All notable changes to this package are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project follows
[Semantic Versioning](https://semver.org/).

## [1.0.0]

First release under Nimble Tech.

### Added
- gRPC server and client builders with functional options.
- Recovery, Sentry, retry, timeout and OpenTracing/OpenTelemetry interceptors.
- Tests, golangci-lint config, GitHub Actions CI and dependabot.

### Fixed
- Constructors return an independent instance instead of mutating a shared
  package-level default.
