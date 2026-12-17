# Testing evidence

[Documentation index](README.md)

Confidence comes from:

- all 13 Allen relations across all four bound modes;
- randomized union/intersection/difference conservation;
- exhaustive hourly circular complements across all bounds;
- fixed regression tests for surviving singleton subtraction boundaries;
- strict notation round trips and generated PHP fixtures for bounds, local
  values, duration arithmetic, time arithmetic, interval kinds, predicates,
  algebra, complement, splitting, and stepping;
- fuzz targets for instant/date/daily/duration/time notation, split progress,
  set normalization, both wire paths, and both PostgreSQL range paths;
- race tests with concurrent reads over shared immutable values;
- PostgreSQL 18 range and multirange integration;
- Gremlins arithmetic and conditional mutation operators;
- allocation-reporting benchmarks for relations, parsing, 1,000-period
  normalization, splitting, daily algebra, and early limit rejection.

CI runs `scripts/check.sh` on pull requests and pushes: vet, race-enabled
tests with the `integration` tag against a PostgreSQL service container,
glippy, govulncheck and gosec, plus the documentation check and a fuzz smoke
for all fourteen fuzz targets. Standalone `go test ./...` runs deterministic
tests and fuzz corpus regressions without sibling checkouts. Live PostgreSQL
tests require the `integration` tag and `TEMPORAL_POSTGRES_DSN` pointing at
disposable data.

For active fuzz exploration select one target and a 2s budget; mutation
testing is optional and local. Neither is a universal PR prerequisite. No new race campaign is added for immutable algebra.
Public API, codec, specification and PostgreSQL changes retain affected
compatibility, conformance, integration and direct-consumer evidence. See
[contributor verification](../CONTRIBUTING.md#verification) for copyable commands
and explicit PHP/release routes; [`ci.yml`](../.github/workflows/ci.yml) holds
the fourteen-target fuzz mapping. The manual PostgreSQL 18.6 release check
does not substitute for ordinary hosted CI or actual public publication.

The requirement-by-requirement truth tables, algebra laws, resource budgets,
interoperability runs, and mutation classifications are recorded in the
[hardening report](hardening.md).
