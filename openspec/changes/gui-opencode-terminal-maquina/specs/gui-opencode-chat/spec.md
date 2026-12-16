# Spec Delta

## ADDED Requirements

### Requirement: The inspector shows OpenCode tasks
The session inspector SHALL show the task list an OpenCode chat reports, and SHALL state that nothing is reported only when the session sends none by design.

#### Scenario: Task list reported
- **WHEN** an OpenCode turn reports tasks
- **THEN** the inspector lists them with their state
