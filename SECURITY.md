# Security policy

## Reporting

Report vulnerabilities privately through GitHub Security Advisories. Do not
include secrets, production data, or exploit payloads in a public issue.

Include the affected module and version, impact, reproduction, preconditions,
and any suggested mitigation. Maintainers assess severity, coordinate a fix
and publish a GitHub security advisory for confirmed vulnerabilities.
Targets begin when sufficient private evidence exists to reproduce or bound
the report; the owner explains any changed target to the reporter.

## Supported versions

Only the latest minor of the latest released major receives security fixes.
Superseded majors, including v1.1 and v2, remain published but receive no
further releases. The security model applies to the `/v3` module. Published
tags and GitHub releases establish version availability.

## Threat model

The package treats notation, JSON, SQL range text, sequence inputs, and split
parameters as untrusted. `temporal.Limits` bounds parse bytes, precision, error
and output bytes, parser depth, input/output period counts, and steps. Parsers
require valid UTF-8, ASCII grammar tokens, complete consumption, duplicate-free
JSON objects, unique ordered notation components, and checked arithmetic.

Set operations reject cardinality expansion before returning partial output.
Iterators reject zero and negative steps and prove progress. Returned slices
are copies. PostgreSQL adapters reject unbounded, empty, NULL-as-value, and
microsecond-loss cases unless represented explicitly by nullable wrappers.

DST resolution is outside core algebra. Callers must supply a location and a
`calendar/timezone.Resolution`; no implicit local timezone is consulted.

Known residual risks are documented in [docs/security.md](docs/security.md).
