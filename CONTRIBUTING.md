# Contributing to OFN

OFN is currently in the architecture-baseline phase. Contributions should improve clarity, testability, security, and interoperability without prematurely expanding scope.

## Before contributing

1. Read the [Vision](docs/vision/VISION.md), [Principles](docs/vision/PRINCIPLES.md), [Architecture](docs/architecture/ARCHITECTURE.md), and [Threat Model](docs/security/THREAT-MODEL.md).
2. Search existing issues and pull requests before proposing duplicate work.
3. For substantial architectural changes, open an issue or design discussion before implementation.
4. State assumptions, alternatives, operational costs, and security implications.

## Documentation changes

- Use clear, precise English.
- Distinguish current behavior, proposed design, and unresolved questions.
- Prefer normative language only when a requirement is intentional and testable.
- Link related decisions and specifications.
- Do not describe planned functionality as implemented.
- Keep examples explicitly illustrative unless they are part of a versioned specification.

## Protocol and architecture proposals

A proposal should include:

- Problem statement and motivation.
- Scope and non-goals.
- Proposed behavior and interfaces.
- Trust and threat-model implications.
- Compatibility and migration considerations.
- Failure modes and operational requirements.
- Alternatives considered.
- Testable acceptance criteria.

Protocol proposals may later be assigned an RFC number. RFC numbering and acceptance rules will be formalized after the governance process is reviewed.

## Pull requests

- Keep changes focused and reviewable.
- Explain why the change is needed.
- Include tests for implementation changes.
- Update documentation when behavior or requirements change.
- Do not bundle unrelated refactoring with protocol changes.

## Security issues

Do not publish exploitable vulnerabilities or sensitive operational details in public issues. Follow [SECURITY.md](SECURITY.md) for the current project security policy.

## Licensing

By submitting a contribution, you agree that it is distributed under the repository's MIT License. Do not submit material you do not have the right to contribute.
