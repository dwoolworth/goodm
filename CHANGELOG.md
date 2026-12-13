# Changelog

All notable changes to this project will be documented in this file.

## [0.6.2] - 2026-12-13

### Added
- `ConnectWithOptions(ctx, *options.ClientOptions, dbName)`: `Connect` with caller-built client options, for driver settings a connection string cannot carry or that are derived from the parsed URI. It stores the database globally like `Connect`, which now delegates to it unchanged (MSA-494).

## [0.6.1] - 2026-09-25

### Fixed
- `IndexMismatchRebuild` no longer drops a non-unique index before recreating it as unique. On MongoDB 6.0+ (binary and featureCompatibilityVersion) the index is converted in place with `collMod` (`prepareUnique: true`, then `unique: true`), so there is no window where the collection is unindexed and a concurrent writer can insert a duplicate that would break the recreate and every subsequent `Enforce`. The read-only duplicate pre-check still runs first, so known duplicates never trigger a `collMod`. If a duplicate slips in between the pre-check and the conversion, `prepareUnique` is reverted and the existing index is left untouched. On any other failure of the final step the index is left in the prepared state (present, new duplicates rejected) and the next `Enforce` completes the conversion. Drop + recreate remains the fallback for servers that don't support `prepareUnique` and for mismatches `collMod` cannot fix (keys, sparse, partial, unique -> non-unique) (MSA-78).

### Added
- `IndexSpec.PrepareUnique` reports an index left in the `collMod prepareUnique` state; `Enforce` mismatch errors name that state explicitly, and `IndexMismatchRebuild` clears a stale one on a non-unique field in place.
- `IndexSpec.HasCollation`, `IndexSpec.HasTTL`, `IndexSpec.Hidden`. Indexes with these options are never converted in place, so a rebuild still normalizes them to a plain unique index.
- The duplicate pre-check now mirrors unique-index semantics for array (multikey) fields and no longer conflates dotted keys such as `a.b` with `a_b`.

## [0.6.0] - 2026-09-24

### Fixed
- `Enforce` now verifies the options of existing indexes instead of accepting any index by name alone. A `goodm:"unique"` field whose existing index is non-unique, sparse, or partial (and the reverse: a plain `index` field with a unique index) is reported as an `EnforcementError` by default. The same check applies to compound indexes. Previously such mismatches were silently skipped, so `unique` tags guaranteed nothing once any index of that name existed (MSA-76 / BUG-3136).

### Added
- `EnforceOptions.IndexMismatchPolicy`: `IndexMismatchError` (default, fail loudly), `IndexMismatchRebuild` (drop and recreate mismatched indexes; refuses to drop when rebuilding a unique index over duplicate data), and `IndexMismatchIgnore` (legacy name-only behavior).
- `IndexSpec` type describing an existing index (keys, unique, sparse, partial).

### Changed
- **Breaking:** `ListExistingIndexes` now returns `map[string]IndexSpec` instead of `map[string]bool`.

## [0.5.0] - 2026-04-21

### Added
- `WithRetry(n)` option for `Update()` with 3-way field-level merge on version conflict. On conflict, re-reads the document, diffs caller's changes against the other writer's changes, and auto-merges if the changed fields are disjoint. Returns `*MergeConflictError` (with field names) when both sides modified the same field. (#5)
- `*MergeConflictError` error type listing the conflicting bson field names.
- Auto-refresh of in-memory version on version conflict (even without retry) to prevent cascading write failures.

## [0.4.0] - 2026-04-20

### Added
- `UpdateFields()` for partial `$set` updates without optimistic locking — ideal for concurrent writers touching disjoint fields (e.g. progress tracking, heartbeats). Runs middleware, sets `updated_at`, increments version, and reflects changes back onto the struct. (#4)
- `UnsetFields()` option for `Update()` to atomically remove fields from MongoDB documents via `ReplaceOne`. Validates against schema to prevent unsetting required, managed, or unknown fields. (#3)

### Changed
- Reduced cyclomatic complexity across 9 functions (all now ≤15) for Go Report Card gocyclo score improvement.
- Fixed `gofmt -s` formatting in `inspect.go`, `generate.go`, and `middleware.go`.

## [0.3.0] - 2026-03-29

### Added
- Documentation site with mkdocs-material and GitHub Pages deployment.
- CI workflow with multi-version Go and MongoDB matrix testing.
- Example tests and README improvements.

## [0.2.0] - 2026-03-28

### Added
- Subdocument support for nested struct validation, defaults, and schema introspection.
- Schema defaults on Create and versionKey optimistic concurrency.

## [0.1.1] - 2026-03-27

### Added
- Makefile, duplicate registration guard, ldflags version, and BatchPopulate.
- Array ref support in Populate and BatchPopulate.

## [0.1.0] - 2026-03-26

### Added
- Initial release: schema-driven ODM for MongoDB in Go.
- CRUD operations with lifecycle hooks, validation, middleware, and population.
- CLI with discover, migrate, and inspect commands.
