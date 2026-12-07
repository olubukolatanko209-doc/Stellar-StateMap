# Security Policy

## Scope

StateMap is a **read-only** indexing service. It never holds private keys, signs transactions, or submits anything to the network. Its attack surface is limited to:

- The REST API (unauthenticated by default; network-level access control is the operator's responsibility)
- The ingestion pipeline and its parsing of untrusted XDR from ledger data
- Dependency vulnerabilities in Go modules

## Supported Versions

| Version | Supported |
|---------|-----------|
| `main` (pre-alpha) | Yes |

Once versioned releases exist, only the latest minor release within a supported major version will receive security fixes.

## Reporting a Vulnerability

**Do not open a public GitHub issue for security vulnerabilities.**

Send a report by email to **security@statemap.dev** (or, before that address is set up, open a [GitHub Security Advisory](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing/privately-reporting-a-security-vulnerability) on this repository).

Please include:

1. A description of the vulnerability and its potential impact.
2. Steps to reproduce or a proof-of-concept (if applicable).
3. The version or commit hash you tested against.
4. Any suggested mitigations, if you have them.

We will acknowledge receipt within **2 business days** and aim to publish a fix within **14 days** of confirmation for critical issues.

## Disclosure Policy

We follow coordinated disclosure. We ask that you give us a reasonable time to fix the issue before publishing details publicly. We will credit reporters in the release notes unless you prefer to remain anonymous.

## Out of Scope

- Vulnerabilities in Stellar core, Stellar RPC, or the Galexie data lake are out of scope for this project. Please report those to the [Stellar Development Foundation](https://www.stellar.org/security).
- Issues that require physical access to the host machine or that are the result of operator misconfiguration (for example, exposing the API to the internet without authentication) are out of scope.
