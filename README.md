# KVR · Key-Value Repeater

> **AI Slop** · Built with Codex and Qwen. The flashcards are yours to memorize.

KVR is a local key–value flashcard app with spaced repetition. Practice in either direction by revealing the answer or typing it from memory.

## Quick start

Download and extract the [latest release](https://github.com/TMateusz1/kvr/releases/latest) for your platform, or [build from source](#build-and-check). Both give you a single `kvr` executable.

Run `./kvr` and open http://127.0.0.1:8787 in your browser. Stop with Ctrl+C. The executable contains the whole UI and SQLite engine. Accounts live in the selected SQLite database.

## Accounts

On the first launch with each database, KVR creates **admin** and assigns it all existing decks, cards and review history. Set `KVR_ADMIN_PASSWORD` before starting or save the random password printed once in the startup log (`docker compose logs kvr` for Compose). Protect those logs. Changing the variable later has no effect on initialized accounts. Only admin can open Settings, select the database for the next launch or configure AI.

Choose **Create account** for a separate account with an empty **My cards** deck. Usernames are unique ignoring case and use 3–32 ASCII letters, digits, underscores or hyphens. Use a strong password of 15–128 characters, such as a passphrase of several unrelated words. There is no email verification or password reset. Sessions last seven days or until sign-out.

Registration is open to anyone who can reach KVR. Every account can use the same provider key when AI is enabled, which may incur charges. Keep access limited to trusted users.

## Decks

Choose **New deck** to start a collection. Give it a title and describe the relationship between the two sides. For example, a **Chemistry** deck might use “Element name in English → chemical symbol”. In **Cards**, use the pencil beside the title to edit the deck.

Keep each card to one key and one short value, such as **Iron → Fe**. Put longer definitions and explanations in Notes. To move a card, edit it and choose a different deck. Its schedule follows it. Past ratings stay in the deck where you earned them.

The deck selector controls Cards, Study, bonus practice and Stats. New databases start with **World capitals**. Collections from before deck support appear under **My cards**.

## Study

Choose **Key → Value** or **Value → Key** and a mode.

- **Reveal** flips the card on a click or Space.
- **Write** lets you type your answer and press Enter to check it. Choose **Show answer** to skip. Case and extra whitespace are ignored. Accents and punctuation count.

Rate with **1** Again, **2** Hard, **3** Good or **4** Easy. A scheduled rating updates the review schedule. Both directions share the same review history. This browser remembers your choices.

### Bonus practice

After a session summary or once you catch up on every due card, KVR offers bonus practice. Keep drilling without touching the schedule. No bonus rating moves a due date, even in **All** mode.

- **Weak cards** drills the 15 cards with the highest share of Again and Hard ratings.
- **Mistakes** replays cards you rated Again or Hard in the last 7 days, newest mistake first.
- **Ahead** previews cards due in the next 7 days.
- **Random** shuffles 20 cards. **Reverse** does the same in the opposite direction.
- **All** runs every card in due order.
- **Endless** keeps drawing one card at a time from the weak, mistakes, ahead and random pools with weights 40/25/20/15. It avoids immediate repeats and prioritizes newly due cards.

Bonus ratings still count in your stats and feed the weak and mistakes pools.

## Stats

Stats shows your review history grouped by the browser's local day. Pick a period of 7, 30 or 90 days or all time. The dashboard separates scheduled reviews from bonus practice, so extra drilling is easy to tell apart from your spaced repetition. Recall is the percentage of ratings other than Again. In Cards, hover or focus a key to see its counts in this deck split into scheduled reviews and bonus practice.

Every rating records an event with the deck ID, card ID, time and rating. Bonus events also carry their practice mode. Events stay after you delete a card and never include its text. Only reviews made after the upgrade to schema version 2 appear. KVR does not invent history for earlier reviews.

## Optional AI tools

AI is off by default. In **Settings**, check **Enable AI**, enter your provider's API key and model ID, and save. Use the default OpenAI base URL `https://api.openai.com/v1` or enter an OpenAI-compatible base URL such as `https://openrouter.ai/api/v1`. KVR appends `/chat/completions`. Changing providers clears any draft key and requires entering a key again. If the saved AI fields fail validation at startup, KVR keeps study available and shows a warning in Settings.

Only clicking a button marked **AI** sends a request. Saving settings checks the fields locally. Provider charges may apply.

Every AI request includes the deck title and description. Leave private information out of those fields.

- **Study → Hint** sends the visible side and the expected answer. KVR asks for a short clue and checks for the answer in the response. Switching modes, directions, cards or decks dismisses the hint and cancels pending requests. Your provider may still charge for a request it received.
- **Stats → Summarize mistakes** sends up to 100 current pairs with the most Again and Hard ratings in this deck, plus their counts. It includes practice and all time periods. The model suggests what to revisit and a memory exercise.
- **Cards → Generate cards** sends a count of 1–30 and an optional focus such as “transition metals”. The deck description tells the model which side is which and what language to use. KVR checks the batch before saving it, including an 80-character limit per side. Review new cards for accuracy and overlap with existing cards.

KVR stores the key in plain text under `[ai]` in the local `config.toml`. Settings shows the file path. Turning AI off hides the tools and retains the key. To erase it, stop KVR and clear `api_key` with `enabled = false`. Protect config backups and keep KVR on a trusted device.

## Build and check

```sh
mise trust
mise install
mise exec -- hk install --mise
mise run build
mise run test
mise run lint
mise exec -- hk run pre-commit --all
mise run smoke
mise run run
```

Use `mise run dev` for isolated data under `.dev/`. The smoke test uses Bash, curl and jq. With Playwright and its Chromium installed, run `KVR_BROWSER=1 mise run smoke` to test both directions and modes in an isolated browser. Run `hk run pre-commit` to check staged changes. Rebuild after changing web assets. The build uses Node to compile the Vue 3 client with Vite, Tailwind CSS and VueUse, and Go to embed it. Only the resulting `kvr` executable is needed at runtime. Run `mise run sqlc` after editing the SQL in `internal/store/sqlc`, because that step rewrites the committed Go in `internal/store/db`. Ordinary builds need no code generation. To build without mise, run the following from the repository root.

```sh
npm --prefix web ci
npm --prefix web run build
CGO_ENABLED=0 go build -trimpath -o kvr ./cmd/kvr
```

## Docker Compose

```sh
docker compose up -d --build --wait
docker compose ps
docker compose logs -f kvr
```

Open http://127.0.0.1:8787. Copy [`.env.example`](.env.example) to `.env` next to `compose.yaml` to configure the service. Run `docker compose up -d --build --wait` after changing values. The native binary reads exported environment variables directly. Compose handles the `.env` file.

| Variable | Purpose | Default |
| --- | --- | --- |
| `KVR_ADMIN_PASSWORD` | Initial admin password for a new or upgraded database | Generated once in logs |
| `KVR_ADDR` | Bind IP without a port | `127.0.0.1` locally, `0.0.0.0` inside Docker |
| `KVR_PORT` | App port, 1 to 65535 | `8787` |
| `KVR_DB` | Absolute SQLite filename. Locks path editing in Settings while set. | Path from config.toml |
| `KVR_HOST_PORT` | Compose port on host loopback | Same as `KVR_PORT` |
| `KVR_CONFIG_HOME` | Compose value for `XDG_CONFIG_HOME` | `/state/config` |
| `KVR_DATA_HOME` | Compose value for `XDG_DATA_HOME` when generating the default database path | `/state/data` |

For example, this Compose `.env` serves KVR at http://127.0.0.1:9090 and keeps its database on the persistent volume.

```dotenv
KVR_ADDR=0.0.0.0
KVR_PORT=8787
KVR_HOST_PORT=9090
KVR_DB=/state/data/vocabulary.db
```

Keep the container listening on `0.0.0.0` for Docker port forwarding. Compose publishes only on the host's loopback interface. For a native run, use `KVR_PORT=9090 KVR_DB="$HOME/kvr.db" ./kvr`. Explicit `-addr IP:port` and `-db` flags override the environment. Avoid non-loopback native addresses on untrusted networks because the built-in server uses unencrypted HTTP.

The image contains the Linux KVR executable. It runs as UID and GID 10001, with a read-only root filesystem in Compose. The built-in health check polls `/api/health`. Compose restarts the service after engine restarts unless you explicitly stop it.

Compose creates a separate named volume at `/state`. The default database is `/state/data/kvr/flashcards.db` and settings live at `/state/config/kvr/config.toml`. Settings paths refer to the container filesystem. Keep them under `/state` for persistence. The native database stays separate. Never run two instances against the same SQLite file.

### Back up and upgrade

Stop KVR before copying the volume contents. Back up before upgrading. Every start applies pending migrations with Goose before the service answers its first request, and older releases cannot read a newer schema. Keep one replica against a database so those migrations never meet a second writer. Run these commands from the same Compose project directory.

```sh
docker compose stop kvr
backup="kvr-backup-$(date +%Y%m%d-%H%M%S)"
mkdir -m 700 "$backup"
docker compose cp kvr:/state/. "$backup/"
docker compose up -d --build --wait
```

Keep a copy outside the project. Verify that the backup includes the config and database. To restore, stop the service, preserve the current files, then copy your backup into the mounted volume with ownership 10001:10001 before starting it again. `docker compose down` retains the named volume. Adding `-v` deletes it.

KVR serves plain HTTP. Keep the port bound to localhost. The `-container` flag is for the isolated container network and listens on all IPv4 interfaces there. Avoid sharing its network with untrusted containers.

## Data

Settings shows the current file and the configuration location. By default these are `~/.local/share/kvr/flashcards.db` and `~/.config/kvr/config.toml`, respecting XDG_DATA_HOME and XDG_CONFIG_HOME. To select a different database, save an absolute file path in Settings and restart. A fresh file gets sample cards. To move existing cards, stop KVR first, copy the closed database to the desired destination, then edit config.toml before restarting.

```toml
db_path = "/Users/me/Google Drive/KVR/flashcards.db"
```

For temporary selection use `./kvr -db "/absolute/path/cards.db"` or KVR_DB. To change port use `./kvr -addr 127.0.0.1:9090`.

KVR tracks its schema in SQLite user_version and version 5 is current. Every start applies pending migrations with Goose, each one transactional, before the server answers a request. Legacy databases from versions 1–4 upgrade in place and keep every card, review event and count. Version 3 marks which events came from bonus practice. Version 4 adds decks to cards and review events. Version 5 adds accounts, deck ownership and sessions. The eight sample cards are written only into a brand-new database, so an upgraded collection never gains them. Older releases cannot read a newer schema. Back up before upgrading. Stop KVR and copy the closed database file to a safe place.

Prefer a local disk. For a synced folder, mark the file available offline and pause sync during use. Run one instance on one machine at a time. Close it and finish syncing before opening elsewhere. Keep separate backups. SQLite locking cannot coordinate independent cloud copies. Avoid streaming and network filesystems. Protect database backups as they contain all accounts, password hashes and study data.

See [ARCHITECTURE.md](ARCHITECTURE.md) for storage, scheduling and extension points.

## Releases

See [Publishing KVR](docs/releasing.md) for the GitHub Actions setup, Docker Hub credentials, release tags, local packaging checks and deployment of a pinned image.
