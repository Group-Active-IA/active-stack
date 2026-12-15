# Spec Delta

## ADDED Requirements

### Requirement: OpenCode provider status
The machine overview SHALL report that OpenCode has a configured provider when its official status command reports credentials, and unknown otherwise. It MUST NOT report that no provider exists, read credential files or expose provider names or secrets.

#### Scenario: Providers configured
- **WHEN** the command reports one or more credentials
- **THEN** the overview shows that a provider is configured

#### Scenario: No credentials reported
- **WHEN** the command reports none, fails or its output cannot be parsed
- **THEN** the status is unknown
