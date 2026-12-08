# Security Policy

## Reporting a vulnerability

Report suspected vulnerabilities privately to **security@3leaps.net**. Do not
open a public issue for a security report. Include the licvet version
(`licvet --version`), the platform, and the smallest input that shows the
problem.

You will get an acknowledgement, and coordinated disclosure is expected: please
allow time for a fix before publishing details.

## Scope

`licvet` reads files you point it at and prints a verdict. Reports of interest
include:

- a license file that passes the check when it should fail (wrong license,
  appended text, false recognition);
- unbounded memory or CPU use on crafted input;
- path handling that reads outside the paths you named;
- a defect in the release or CI supply chain.

## Supported versions

Only the latest release receives fixes during early development.

## Verifying releases

Release assets are installed with [sfetch](https://github.com/3leaps/sfetch),
which verifies the release before installing it.
