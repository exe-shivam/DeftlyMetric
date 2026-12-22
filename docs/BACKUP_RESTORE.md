# Backup & Restore - DeftlyMetric

- Back up the `deftlymetric_data` volume (`/data`) regularly (or configure upstream S3 snapshots in `server/snapshots/`).
- Stop the container before restoring `/data`, replace the archive contents, verify permissions, and restart.
