## Why

GUI-11 gives the person an independent verification report and a controlled path to update the panel from an official release. Updating a running Windows binary requires releasing the old listener and recovering when the new panel cannot start.

## What Changes

- Publish a read-only JSON verification report and the machine backup history.
- Resolve the available official version without a disk write and require confirmation of that version before applying.
- Reuse the published SHA-256 check and executable backup.
- Restart on the original port, reaping unsuccessful candidates and restoring the old executable if the replacement is not ready.

## Capabilities

### New Capabilities

- `gui-machine-maintenance`: verification with JSON output and restart-aware self-update.

### Modified Capabilities

None.

## Impact

Local GUI, the verification engine and the official release updater. All machine maintenance routes use the GUI session controls.
