## Context

Snapshotter and RestoreService handle file entries, including legacy plain manifests, compressed archives and persistent guards. Installer scratch backups and auto-retention use the parent store. GUI operations maintain their own restore points and history in a private child store.

## Goals

- Reuse the existing backup formats and make legacy install and uninstall slots selectable.
- Protect every changed file with a retained recovery point.
- Prevent recursive deletion of directories and record interrupted attempts.

## Decisions

Accept explicit configuration file paths within the supplied home and reject symlinks, special files and destinations inside the backup store. Snapshot before the first destination write. An existing directory originally absent is only removed when empty. If restoring fails, apply the pre-restore snapshot to recover the affected destinations. A newly created parent directory can remain empty.

The journal stores an attempt before a write and atomically records the outcome. Its data includes operation, time, status, and backup IDs. Operation failures preserve the recovery point. GUI operations serialize inside the process. Other tools may still edit destination files independently.

## UI Mockups

Decision: no (no UI). GUI-10 consumes the service and owns the UI review.
