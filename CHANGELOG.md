# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Initial release preparation

## [0.1.0] - 2025-12-22

### Added

- `canon init` - Initialize `.canon/` directory structure
- `canon list` - List all canonical rules (decisions, invariants, constraints)
- `canon check` - Validate proposed changes against canonical rules
- `canon explain` - Show detailed information about a specific rule
- `canon export` - Export all rules to a single JSON file
- `canon import` - Import rules from a JSON file
- `canon version` - Display version information
- `--json` flag for machine-readable output (check, list, explain, init, version, export, import)
- `--dir` flag to specify custom canon directory location
- Comprehensive test coverage for core functionality
- Multi-platform support (Linux, macOS, Windows)
- Multi-architecture support (amd64, arm64)
- Docker image support
- CI/CD pipelines (GitHub Actions)
- Automated releases with GoReleaser

### Changed

- N/A (initial release)

### Fixed

- N/A (initial release)

### Security

- N/A (initial release)

---

**Note**: For detailed release notes, see [GitHub Releases](https://github.com/aze3ma/canon/releases).
