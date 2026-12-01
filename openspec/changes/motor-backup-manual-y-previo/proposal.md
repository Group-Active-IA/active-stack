## Why

GUI-09 needs reusable backup operations before GUI-10 can offer configuration changes and restoration. An explicit restore can overwrite existing files, so it needs a recovery point and a record of the result.

## What Changes

- Add a manual configuration backup and a list of its restore points.
- Create a recovery point before restoring and recover it if a restore fails after writing.
- Record attempts and results locally.

## Capabilities

### New Capabilities

- `gui-backup-operations`: Manual backup, protected restore, and operation history for the GUI.

### Modified Capabilities

None.

## Impact

Adds a service in `internal/backup`. Existing installer rollback and legacy command entry points keep their contracts.
