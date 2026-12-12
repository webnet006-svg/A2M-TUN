# Security policy

## Reporting a vulnerability

Please do not report security vulnerabilities in public issues or pull requests.
Send a private report to the maintainers listed in the repository metadata and
include:

- the affected version or commit;
- a concise description of the impact;
- reproducible steps or a minimal proof of concept;
- any suggested mitigation.

Do not include real credentials, private keys, user data, or production
configurations in the report.

## Deployment requirements

- Configure a non-empty API secret before exposing the API service to a network.
- Keep the debug HTTP listener disabled or bound to loopback only.
- Use TLS for remote API access.
- Replace every credential in example configurations before deployment.
- Treat crash reports and configuration snapshots as sensitive data.
