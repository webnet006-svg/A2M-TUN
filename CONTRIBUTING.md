# Contributing

## Local workflow

This repository is built and validated by GitHub Actions. Do not rely on a
local build as proof of correctness. Open a pull request and use the required
checks reported by GitHub.

Before opening a pull request, review the diff, update relevant documentation,
and add focused tests when behavior changes. Do not commit credentials,
private keys, generated archives, or machine-specific files.

## Security-sensitive changes

Changes involving authentication, TLS, routing, filesystem permissions,
archive extraction, process execution, or release workflows require an explicit
security review in the pull request description.

See [SECURITY.md](SECURITY.md) for vulnerability reporting guidance.
