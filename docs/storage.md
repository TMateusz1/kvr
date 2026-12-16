# Storage, backups and upgrades

Stop KVR and back up the database and config before upgrading. Keep the two files together. Each database has its own accounts and sessions. The config holds the shared AI key and database location.

## Native installation

Copy both files while KVR is stopped. Replace the executable with the new release and start it. To roll back, stop KVR and restore the old executable and its matching backup.

### Database location

Settings shows the current file and the configuration location. By default these are `~/.local/share/kvr/flashcards.db` and `~/.config/kvr/config.toml`, respecting XDG_DATA_HOME and XDG_CONFIG_HOME. To select a different database, save an absolute file path in Settings and restart. A fresh file gets sample cards. To move existing cards, stop KVR first, copy the closed database to the desired destination, then edit config.toml before restarting.

```toml
db_path = "/Users/me/Google Drive/KVR/flashcards.db"
```

For temporary selection use `./kvr -db "/absolute/path/cards.db"` or KVR_DB. To change port use `./kvr -addr 127.0.0.1:9090`.

KVR upgrades databases from schema versions 1–5 to version 6 automatically. Older releases cannot open the upgraded file. Only a brand-new database gets sample cards.

Prefer a local disk. For a synced folder, mark the file available offline and pause sync during use. Run one instance on one machine at a time. Close it and finish syncing before opening elsewhere. Keep separate backups. SQLite locking cannot coordinate independent cloud copies. Avoid streaming and network filesystems. Protect database backups as they contain all accounts, password hashes and study data.

## Docker Compose

Compose creates a separate named volume at `/state`. The default database is `/state/data/kvr/flashcards.db` and settings live at `/state/config/kvr/config.toml`. Settings paths refer to the container filesystem. Keep them under `/state` for persistence. The native database stays separate. Never run two instances against the same SQLite file.

Run these commands from the Compose project directory to back up both files.

```sh
docker compose stop kvr
backup="kvr-backup-$(date +%Y%m%d-%H%M%S)"
mkdir -m 700 "$backup"
docker compose cp kvr:/state/. "$backup/"
```

Keep a copy outside the project. Verify that the backup includes the config and database. To restore, stop the service, preserve the current files, then copy your backup into the mounted volume with ownership 10001:10001 before starting it again. `docker compose down` retains the named volume. Adding `-v` deletes it.

For a published image, update `KVR_IMAGE` in `.env` to the new version and run the following in the same project directory.

```sh
docker compose pull kvr
docker compose up -d --no-build --wait
```

For a local build, leave `KVR_IMAGE` unset and run `docker compose up -d --build --wait` from the updated source tree.

When upgrading from a version without accounts, sign in as `admin` to see the migrated decks. Unless you set `KVR_ADMIN_PASSWORD` before the upgrade, retrieve the generated password with `docker compose logs kvr`.
