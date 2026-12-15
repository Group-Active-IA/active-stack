# Spec Delta

## ADDED Requirements

### Requirement: OpenCode provider status
The machine overview SHALL report whether the installed OpenCode has at least one configured provider, using only its official status command. It MUST NOT read credential files or expose provider names or secrets.

#### Scenario: Providers configured
- **WHEN** the command reports one or more credentials
- **THEN** the overview shows that a provider is configured

#### Scenario: Unrecognised output
- **WHEN** the command fails or its output cannot be parsed
- **THEN** the status is unknown
