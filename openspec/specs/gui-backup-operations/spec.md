# gui-backup-operations Specification

## Purpose

GUI-09 needs reusable backup operations before GUI-10 can offer configuration changes and restoration. An explicit restore can overwrite existing files, so it needs a recovery point and a record of the result.

## Requirements

### Requirement: Manual configuration backups

The backup service SHALL create an identifiable restore point from a caller-supplied set of configuration file paths.

#### Scenario: Back up selected files

- **WHEN** a manual backup succeeds
- **THEN** it is listed with its identifier and includes the prior contents and state of the selected files

### Requirement: Recovery before restore

The backup service SHALL persist the current destination state before applying a restore and SHALL attempt to recover that state if restoring fails after writing.

#### Scenario: Restore with a current file

- **WHEN** a backup restores a file that has since changed
- **THEN** a retained pre-restore backup can recover the previously current contents

#### Scenario: Restore fails after a write

- **WHEN** restoring terminates with an error after applying a change
- **THEN** the service restores the affected current configuration from its recovery point and reports failures accurately

### Requirement: Backup operation history

The backup service SHALL persist each attempted manual backup and restore and SHALL record the resulting success or failure.

#### Scenario: An operation fails

- **WHEN** the selected backup cannot be loaded
- **THEN** the attempted restore appears in history as failed
