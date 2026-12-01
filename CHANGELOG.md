# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- Go 1.27 or newer is required.
- node 24 or newer is required.

### Fixed

- Parsing a `white-space` declaration in a `style` attribute matches browsers: the property name is matched ASCII
  case-insensitively (`WHITE-SPACE: pre` preserves whitespace), and non-ASCII letters in the value are not folded.
- Parsing a `white-space` declaration in a `style` attribute matches browsers for `!important`: it is not part of the
  value (`white-space: pre !important` preserves whitespace), and an important declaration is kept over later
  declarations which are not important.

## [0.2.0] - 2026-06-14

### Added

- `Node.nodesBetween`, `Node.textBetween`, `Fragment.nodesBetween`, and `Fragment.textBetween` methods.
- Support for `consuming`, `ignore`, `skip`, and `closeParent` in JSON schema.
- `ParseOptions.RuleFromNode` parse option.

### Changed

- `NewSchema` takes a `SchemaCallbacks` argument instead of a `validators` map.

## [0.1.0] - 2026-06-14

### Added

- Port of prosemirror-model, v1.25.8.

[unreleased]: https://gitlab.com/tozd/go/prosemirror/-/compare/v0.2.0...main
[0.2.0]: https://gitlab.com/tozd/go/prosemirror/-/compare/v0.1.0...v0.2.0
[0.1.0]: https://gitlab.com/tozd/go/prosemirror/-/tags/v0.1.0

<!-- markdownlint-disable-file MD024 -->
