# KVR · Key-Value Repeater

KVR is a self-hosted flashcard app for spaced repetition. Build decks of pairs like **Iron → Fe**, study in either direction and track recall over time. Each account has private decks and stats. Optional AI tools give hints, summarize mistakes and generate cards.

KVR runs as one executable with a browser interface and SQLite storage. **Upgrading?** [Back up your data](docs/storage.md) first. KVR migrates existing decks and history to the `admin` account on startup.

## Install

### Linux or macOS

Download the [latest release](https://github.com/TMateusz1/kvr/releases/latest) for your OS (`linux` or `darwin`) and CPU (`amd64` for Intel/AMD or `arm64` for Apple silicon and ARM64 Linux). Extract the archive and run `./kvr` in that directory. Stop it with Ctrl+C. The macOS executable is unsigned.

### Docker Compose

Download [compose.yaml](compose.yaml) and [.env.example](.env.example) into the same directory. Copy the example to `.env`, set `KVR_IMAGE=tmateusz/kvr:v0.4.0` and run the following commands.

```sh
docker compose pull kvr
docker compose up -d --no-build --wait
docker compose logs kvr
```

Compose stores your data in a named volume. To build from a source checkout instead, leave `KVR_IMAGE` unset and run `docker compose up -d --build --wait`.

## First sign-in

Open [http://127.0.0.1:8787](http://127.0.0.1:8787). Sign in as **admin** with the password printed once in the terminal or container logs. To choose it yourself, set `KVR_ADMIN_PASSWORD` **before the first start** with each database. In Compose, single-quote the password to keep `$` literal. Save it securely and remove it from `.env` after setup. There is no password reset.

Choose **Create account** for a separate, empty collection. Only admins can change Settings. Registration is open to anyone who can reach KVR, and all accounts share the configured AI key and its usage costs. Keep the built-in HTTP server on localhost.

## Environment variables

The executable reads exported variables. Compose also reads `.env` beside `compose.yaml`. For example, use `KVR_PORT=9090 ./kvr` locally or set `KVR_HOST_PORT=9090` in Compose.

| Variable | Purpose | Default |
| --- | --- | --- |
| `KVR_ADMIN_PASSWORD` | Initial admin password, 15–128 characters with a strength check | Generated once per database |
| `KVR_ADDR` | Listen IP inside the host or container | `127.0.0.1` locally, `0.0.0.0` in Compose |
| `KVR_PORT` | Listen port | `8787` |
| `KVR_DB` | Absolute SQLite path, locks path editing in Settings | From `config.toml` |
| `KVR_IMAGE` | Compose image with a version tag | `kvr:local` |
| `KVR_HOST_PORT` | Compose port on host loopback | `KVR_PORT` |
| `KVR_CONFIG_HOME` | Compose config directory | `/state/config` |
| `KVR_DATA_HOME` | Compose data directory | `/state/data` |

Native installs use `XDG_CONFIG_HOME` and `XDG_DATA_HOME`, defaulting to `~/.config` and `~/.local/share`. See [storage and upgrades](docs/storage.md) for file paths and backups.

[User guide](docs/guide.md) · [Development](docs/development.md) · [Architecture](ARCHITECTURE.md) · [Publishing](docs/releasing.md)
