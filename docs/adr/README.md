# Architecture Decision Records

Design decisions that shape the public API, parsing strategy, or build
targets are recorded here. Each record states the context, the decision and
its consequences, and is never edited after acceptance; a new record
supersedes it.

| ADR | Title | Status |
|---|---|---|
| [0000](0000-use-adrs.md) | Record architecture decisions | Accepted |
| [0001](0001-standalone-repository.md) | Standalone repository and module path | Accepted |
| [0002](0002-parser-scope.md) | Parser scope | Accepted |
| [0003](0003-scanner-resilience.md) | Scanner resilience by default | Accepted |
| [0004](0004-zero-allocation-parsing.md) | Zero-allocation parsing hot path | Accepted |
| [0005](0005-webassembly-target.md) | WebAssembly build target | Accepted |
| [0006](0006-missing-fnc1-recovery.md) | Missing FNC1 recovery heuristic | Accepted |
| [0007](0007-date-parsing-options.md) | Configurable day-zero date policy | Accepted |
| [0008](0008-check-digit-validation.md) | Opt-in GTIN check-digit validation | Accepted |
| [0009](0009-symbol-generation.md) | Symbol generation in a `symbol` sub-package | Proposed |
| [0010](0010-key-check-digit-validation.md) | Check-digit validation for every numeric GS1 key | Accepted |
| [0011](0011-generated-ai-table.md) | Generate the AI table and association rules from the GS1 Syntax Dictionary | Accepted |
| [0012](0012-bracket-notation-detection.md) | Detect bracket notation at the start of the element string | Proposed |
| [0013](0013-check-character-pairs.md) | Validate GS1 check character pairs | Proposed |
| [0014](0014-ean-upc-addons.md) | EAN/UPC add-on symbols | Proposed |
| [0015](0015-combined-ean-upc.md) | Parse combined EAN/UPC scans | Proposed |
| [0016](0016-translated-linters.md) | Translate the Syntax Dictionary linters to Go | Proposed |
