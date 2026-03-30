# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-03-30

### Added

- Compare two `.env` files by key with colored output
- `check` subcommand: auto-detect `.env.example` / `.env.sample` / `.env.template`
- Value masking by default (use `--show-values` to reveal)
- `--ci` flag: JSON output + exit code 1 on missing variables
- `--format json` flag for structured output
- Parser support: comments, empty values, `export` prefix, quoted values, multiline
- CI workflow (GitHub Actions)
- Release automation (GoReleaser)

[Unreleased]: https://github.com/freedom07/envdiff/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/freedom07/envdiff/releases/tag/v0.1.0
