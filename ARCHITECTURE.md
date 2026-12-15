# KVR · Key-Value Repeater

The entry point in `cmd/kvr/main.go` parses flags, opens the store and manages the HTTP listener, timeouts and graceful shutdown. `mise run build` compiles the browser client, then embeds it in one Go executable. The native command and Docker image use this same build path and application code. The image builds the binary for Linux.

## Go packages

| Package | Responsibility |
| --- | --- |
| `internal/study` | `Card`, rating constants and the pure `Schedule` function. Callers supply the clock value. |
| `internal/config` | XDG lookup, TOML defaults, overrides and atomic path changes. |
| `internal/store` | SQLite connection policy, schema, seed data, card queries, review transactions and statistics. The store serializes changes to its settings and supplies SQLite path validation to config. |
| `internal/httpapi` | Chi v5 routes grouped under `/api`, request validation, JSON errors, local access middleware and serving an injected `fs.FS` for static GET and HEAD requests. |

The HTTP handlers use a concrete store. Tests exercise it with temporary SQLite databases. Scheduling and XDG resolution have independent tests. The command tests exercise the embedded assets.

## Frontend

Vue 3 single-file components use the Composition API. `web/src/App.vue` owns navigation, cards, settings, notifications and updates. `api.js` handles JSON requests. Study owns the active queue and answer state. Cards handles search and deletion, CardEditor owns the edit form, and Settings owns the database path form. Local component state and props cover these interactions without a router or global store. Stats groups review events by the browser's local day and reports recall as the percentage of ratings other than Again.

Vite compiles the templates and bundles Vue locally. The npm lockfile pins the dependency tree. Generated assets in `web/dist` are disposable. `web/assets.go` embeds this directory and presents it as the HTTP document root. There is no runtime frontend server, CDN or asset mount. Build the client before invoking Go directly. The mise build, dev, lint and test tasks all depend on the client build.

## Container

A multi-stage Dockerfile isolates Node and Go in build stages. The scratch image runs the binary as a numeric unprivileged user. The listener resolves `-addr` before `KVR_ADDR` and `KVR_PORT`. The `-container` flag changes the default IP to 0.0.0.0. Health checks probe the configured port and translate wildcard addresses to loopback. Compose publishes only on host loopback and keeps settings and SQLite together on a named volume. Native execution remains loopback-only by default. Update the pinned builder versions and digests alongside mise when upgrading toolchains.

## Study

A card always stores an English term and a Polish translation. Direction changes which side appears first. Reveal and Write share the due queue, ratings and summary. Switching either preference discards the current attempt and preserves session progress. The browser remembers both choices in local storage.

Write compares Unicode NFC strings after trimming, collapsing whitespace and lowercasing. Polish diacritics and punctuation matter. A learner may skip a question or self-assess an alternative translation. Only the explicit rating reaches the server. Both directions share a review schedule, so users can switch without duplicating cards or migrating existing databases.

Reviews run inside immediate transactions. Each rating records a review event with the card ID, Unix time and rating in the same transaction as the schedule update. Again resets the interval and returns the card in ten minutes. Hard, Good and Easy start at one, three and five days. Later intervals grow by 1.2, the current ease or 1.3 times the increased ease, respectively. The maximum is 36,500 days. Practice all also updates scheduling.

## Storage

The database path comes from `-db`, then `KVR_DB`, then `db_path` in `$XDG_CONFIG_HOME/kvr/config.toml`. XDG defaults to `~/.config` and `~/.local/share`. The default database is `$XDG_DATA_HOME/kvr/flashcards.db`. Overrides lock path editing. Saving a path checks SQLite compatibility and rolls back a test write before replacing the config. This can create an empty file. The switch takes effect after restart without copying data.

One connection uses DELETE journaling, FULL synchronization and a five-second busy timeout. Use local files that support locks. Pause sync while running, quit before resuming sync and allow replication to finish before changing machines. Independent cloud copies cannot coordinate locks.

Schema version 2 uses SQLite user_version. Startup migrates a version 1 database in one atomic transaction. The migration adds the review events table without fabricating history, so only reviews made after the upgrade appear in statistics. Initialization creates the tables and eight sample rows in a single transaction. Deleting all cards leaves an empty collection on restart. Review events survive card deletion and store no card text. Add transactional migrations in `internal/store/schema.go` and extend compatibility checks in `sqlite.go`. Older releases cannot read version 2 databases, so back up before upgrading. Future decks can use foreign keys.

## HTTP contract

The server accepts loopback hosts and the IP that received the connection. It rejects cross-origin writes. Local clients require no credentials. Requests with bodies use JSON. Errors have an `error` string.

| Route | Behavior |
| --- | --- |
| GET /api/cards | List cards ordered by Unix due time and ID. Search and due filtering run in the browser. |
| POST /api/cards | Create from term, translation and optional notes. |
| PUT or DELETE /api/cards/{id} | Edit text while retaining review state, or delete the card. |
| POST /api/cards/{id}/review | Apply a rating from 1 to 4 and return the updated card. |
| GET /api/stats | List review events in chronological order as a JSON array of {cardId, at, rating}. at is Unix seconds. The array is empty without recorded reviews. |
| GET or PUT /api/settings | Read settings or save an absolute dbPath for next launch. |
