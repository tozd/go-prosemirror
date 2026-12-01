# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.0] - 2026-12-01

### Changed

- Port of prosemirror-model updated to v1.25.13.
- `NodeType.Create`, `NodeType.CreateChecked`, `NodeType.CreateAndFill`, and `MarkType.Create` validate the given
  attribute values, so `Schema.Node`, `Schema.Mark`, JSON deserialization, and HTML parsing validate them as well.
  A value equal to the attribute default is not validated.
- A `body` element without a matching parse rule is parsed as a block element.
- prosemirror-model 1.25.13 is required as a peer dependency of the NPM package.
- `buildSchema` passes attribute validators to prosemirror-model, so attribute values are validated when nodes and marks
  are created, by `Node.fromJSON`, and by `Node.check`, as in Go. A value equal to the attribute default is not
  validated.
- `buildSchema` throws on an unknown validator name and on a parse rule extracting an undeclared attribute, instead of
  throwing during HTML parsing.
- `buildAttrs`, `translateNodeSpec`, and `translateMarkSpec` accept validators and the type name as additional
  arguments.

### Fixed

- `buildSchema` accepts unions of builtin types (like `"string|null"`) in `validate`, as `NewSchema` does.

### Removed

- `NodeType.CheckAttrs` and `MarkType.CheckAttrs` methods. `Node.Check` validates node and mark attributes.

## [0.3.0] - 2026-12-01

### Changed

- Go 1.27 or newer is required.
- node 24 or newer is required.

### Fixed

- Parsing a `white-space` declaration in a `style` attribute matches browsers: the property name is matched ASCII
  case-insensitively (`WHITE-SPACE: pre` preserves whitespace), and non-ASCII letters in the value are not folded.
- Parsing a `white-space` declaration in a `style` attribute matches browsers for `!important`: it is not part of the
  value (`white-space: pre !important` preserves whitespace), and an important declaration is kept over later
  declarations which are not important.
- A `style` attribute is parsed as a list of CSS declarations, as browsers parse it: comments are skipped, escapes in
  property names are decoded, parts which are not declarations are skipped up to the next `;`, and syntactically
  invalid declarations are ignored, so an earlier valid declaration of the same property stays.
- Style rules match declarations with `!important` (`font-weight: bold !important`), and an important declaration is
  kept over later declarations which are not important.
- Parsing `white-space` in a `style` attribute follows Chrome for the `white-space-collapse`, `text-wrap-mode`, and
  `text-wrap` properties, CSS Text 4 values (like `preserve-breaks` or `preserve nowrap`), escapes, comments, invalid
  declarations, and values with `var()` and other substitution functions.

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

[unreleased]: https://gitlab.com/tozd/go/prosemirror/-/compare/v0.4.0...main
[0.4.0]: https://gitlab.com/tozd/go/prosemirror/-/compare/v0.3.0...v0.4.0
[0.3.0]: https://gitlab.com/tozd/go/prosemirror/-/compare/v0.2.0...v0.3.0
[0.2.0]: https://gitlab.com/tozd/go/prosemirror/-/compare/v0.1.0...v0.2.0
[0.1.0]: https://gitlab.com/tozd/go/prosemirror/-/tags/v0.1.0

<!-- markdownlint-disable-file MD024 -->
