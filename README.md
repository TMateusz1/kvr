# KVR · Key-Value Repeater

[![Latest release](https://img.shields.io/github/v/release/TMateusz1/kvr?label=release)](https://github.com/TMateusz1/kvr/releases/latest)
[![CI](https://github.com/TMateusz1/kvr/actions/workflows/ci.yml/badge.svg)](https://github.com/TMateusz1/kvr/actions/workflows/ci.yml)
[![Docker Hub](https://img.shields.io/docker/pulls/tmateusz/kvr?logo=docker&label=Docker%20pulls)](https://hub.docker.com/r/tmateusz/kvr)

**KVR is a self-hosted flashcard app for learning pairs in either direction.** Add *train station → dworzec kolejowy*, practise the Polish translation, then try recalling the English phrase. KVR schedules each direction separately based on how well you remember it.

Run one executable or a Docker container and study in your browser. The interface is built in, your decks and review history live in SQLite, and core study works without external services.

[Install KVR](#run-kvr) · [Screenshots](#screenshots) · [User guide](docs/guide.md) · [Development](docs/development.md)

![KVR Study showing the Polish answer, a daily goal and four recall ratings](docs/screenshots/study.png)

## What you can do

| Task | Features |
| --- | --- |
| **Study** | Flip cards, type answers, translate spoken prompts or listen hands-free. Retry difficult cards in the same session. |
| **Plan reviews** | Choose FSRS or SM-2, set a daily goal and limit how many new cards you introduce. |
| **Track progress** | Find weak words, filter cards by mastery and plan ahead with a 30-day forecast and a year of activity. |
| **Manage your collection** | Keep separate accounts and decks, choose voices for each language and download a database backup as admin. |

**Yes, it’s AI Slop.** AI helped write the app. You can study without an AI account or API key. The [optional AI features](#optional-ai-tools) are off by default.

## Screenshots

Select a screenshot for the full-size view. The examples use a sample English–Polish deck.

| Write with typo feedback | Hands-free recall |
| --- | --- |
| [![A missing letter highlighted in a typed translation](docs/screenshots/write.png)](docs/screenshots/write.png) | [![Hands-free playback pausing before the answer](docs/screenshots/hands-free.png)](docs/screenshots/hands-free.png) |
| **Cards and mastery** | **Yearly activity** |
| [![Vocabulary cards with mastery levels and review dates](docs/screenshots/cards.png)](docs/screenshots/cards.png) | [![Review counts, recall and a 365-day activity heatmap](docs/screenshots/activity.png)](docs/screenshots/activity.png) |
| **Mistake notebook** | **Review forecast** |
| [![Two saved translations ready to retry](docs/screenshots/notebook.png)](docs/screenshots/notebook.png) | [![Upcoming reviews and the deck mastery breakdown](docs/screenshots/forecast.png)](docs/screenshots/forecast.png) |

<details>
<summary>Listen mode on a phone</summary>

<img src="docs/screenshots/mobile.png" width="320" alt="Mobile Listen mode with a Replay button and an answer field">

</details>

## Run KVR

Choose **the executable** for a single-file install on macOS, Linux or Windows, or **Docker Compose** if you already use Docker. Both open at [http://127.0.0.1:8787](http://127.0.0.1:8787) and store data on your computer. Each installation has its own database by default.

### macOS, Linux or Windows

1. Download the archive for your computer from [GitHub Releases](https://github.com/TMateusz1/kvr/releases/latest).
2. Extract it and open a terminal in the folder containing `kvr` (or `kvr.exe` on Windows).
3. Run `./kvr` (or `.\kvr.exe` on Windows). Leave the terminal open and save the admin password printed on first launch.

| Computer | Look for in the filename |
| --- | --- |
| Mac with Apple silicon | `darwin` and `arm64` |
| Mac with Intel | `darwin` and `amd64` |
| Linux on Intel or AMD | `linux` and `amd64` |
| Linux on 64-bit ARM | `linux` and `arm64` |
| Windows on Intel or AMD | `windows` and `amd64` |
| Windows on 64-bit ARM | `windows` and `arm64` |

The macOS and Windows executables are unsigned. Press **Ctrl+C** in the terminal to stop KVR. Run it again to resume.

### Docker Compose

Save [compose.yaml](compose.yaml) and [.env.example](.env.example) in the same folder. Open a terminal there and run the following command.

```sh
cp .env.example .env
```

Open `.env` and uncomment `KVR_IMAGE=tmateusz/kvr:v0.8.3` to use the published image. Then start KVR and read the first-run password from the logs.

```sh
docker compose pull kvr
docker compose up -d --no-build --wait
docker compose logs kvr
```

Use `docker compose stop kvr` to stop and `docker compose start kvr` to resume. **Avoid `docker compose down -v` unless you want to delete your data.**

To build the current source instead, leave `KVR_IMAGE` unset and run `docker compose up -d --build --wait` from the repository folder.

## Sign in and study

1. Open [KVR](http://127.0.0.1:8787) and sign in as **admin** with the password from the terminal or Docker logs. **Save it somewhere safe.** KVR prints it once per database and has no password reset.
2. Try **World capitals**, or choose **New deck** and add a pair in **Cards**. Put longer explanations in **Notes**.
3. Open **Study**. Choose **Reveal** to flip cards with Space or **Write** to type an answer. Rate your recall after each card.
4. Check **Stats** for progress or use bonus practice for extra rounds without changing your review schedule.

Choose **Create account** for a separate collection with its own decks and review history. Registration is open by default. To restrict it, sign in as **admin**, open **Settings**, require **APP_TOKEN**, enter a random token and save. Share it privately with people you invite. Existing accounts can still sign in without it.

### Study options

- **Study → Options → New cards per day** sets an account-wide limit in this browser. Choose unlimited (default), reviews only, or a daily number. The first scheduled rating on either side introduces a card. Practice does not use a slot. The limit resets at local midnight.
- Enable **Learning steps** in Study options to repeat cards rated Again or Hard in the same scheduled session. Retries keep the original direction. Rate Good or Easy to finish a retry. Only the initial rating affects scheduling, daily goals and statistics.
- Choose **Mixed** to alternate key and value prompts. Each side has its own schedule. When only one side has reviews left, KVR finishes those reviews.
- Choose **Listen** to hear the prompt and type its translation. Use **Replay** to hear it again or **Show answer** to skip.
- **Mistakes** in Study opens your notebook of incorrect and almost-correct typed answers. This browser keeps the latest mistake for each card direction, up to 50 entries per account and deck. Retry a prompt to clear it or remove it manually.
- Choose **Hands-free** and start playback to hear each prompt, pause for recall, hear the answer and advance through the deck. Playback skips buried and suspended cards and records no ratings.
- Set **Daily goal** to a target or **Off**. It starts at 20 ratings per day. Scheduled and bonus ratings across all decks count until local midnight. This browser remembers the target for each account.

Listen and Hands-free require browser speech support. Set both deck languages for pronunciation in the correct language.

Choose **Stats → Year** for a rolling 365-day activity heatmap. Select a day to see its count, or use the arrow keys to move by day or week. Scheduled and practice activity have separate views.

**Stats → Forecast** shows the next 30 local days, including overdue reviews today. Choose forward, reverse or both schedules and select a bar for the exact count. The chart shows scheduled dates before any daily new-card limit.

**Cards → Mastery** filters by the weaker direction you have studied. New means no scheduled reviews, Learning means an interval under 7 days, Familiar means 7–20 days and Mastered means at least 21 days. **Stats** shows the deck breakdown.

### Optional AI tools

An admin can enable hints, mistake summaries and card generation in **Settings**. When you use an AI tool, KVR sends relevant deck or card content to the configured provider. All accounts share the same API key and any usage charges. KVR stores the key in plain text in `config.toml`.

### Reading cards aloud

Set the languages for your deck in **Cards**, then use the speaker button in **Study**. Open **Study → Options** to choose both voices. Turn on **Auto-speak answers** to hear answers when you reveal them.

Available voices come from the browser and device you study on, even with Docker. When KVR runs directly on your Mac, Firefox can play **Ewa Premium** through a local recording to avoid a click at the end. Docker uses browser speech for that voice, so the click may return.

## Files and backups

Open **Settings** as admin to see the active paths. These are the defaults.

| File | macOS or Linux | Inside the Docker container |
| --- | --- | --- |
| Accounts, cards and review history | `~/.local/share/kvr/flashcards.db` | `/state/data/kvr/flashcards.db` |
| Settings, database path and optional AI key | `~/.config/kvr/config.toml` | `/state/config/kvr/config.toml` |

Compose keeps both files in a named volume mounted at `/state`. The `.env` file beside `compose.yaml` controls startup. Keep it private.

**Before upgrading or moving KVR**, stop it and back up both files. Run only one KVR instance per database. Choosing a new path in Settings takes effect after a restart and does not move your existing cards. See [backup, restore and upgrade instructions](docs/storage.md) for the Docker commands.

Admins can download a database snapshot from **Settings → Download backup**. Save `config.toml` separately.

## Environment variables

All settings are optional. The executable reads environment variables from your shell. Docker Compose also reads `.env` beside `compose.yaml`.

For example, if port 8787 is busy, run `KVR_PORT=9090 ./kvr` or set `KVR_HOST_PORT=9090` in `.env` and run `docker compose up -d`. Then open [http://127.0.0.1:9090](http://127.0.0.1:9090).

| Variable | What it controls | Default |
| --- | --- | --- |
| `KVR_ADMIN_PASSWORD` | Initial admin password, 15–128 characters with a strength check | Generated once per database |
| `KVR_ALLOWED_HOSTS` | Additional reverse proxy hostnames, comma-separated without schemes, ports or wildcards | Empty |
| `KVR_ADDR` | IP address KVR listens on | `127.0.0.1` locally, `0.0.0.0` inside Compose |
| `KVR_PORT` | Port KVR listens on | `8787` |
| `KVR_DB` | Absolute database path. Locks path editing in Settings | Path in `config.toml` or the default above |
| `XDG_CONFIG_HOME` | Parent directory for native KVR settings | `~/.config` |
| `XDG_DATA_HOME` | Parent directory for native KVR data | `~/.local/share` |

To choose the admin password yourself, set `KVR_ADMIN_PASSWORD` **before the first start**. In `.env`, use single quotes to preserve literal dollar signs. Remove it after setup. Changing it later does not reset the password.

### Reverse proxy

Set `KVR_ALLOWED_HOSTS=study.example.com` and restart KVR. Have the proxy preserve the browser’s Host header (including any nonstandard port) and overwrite `X-Forwarded-Proto` with the incoming scheme. For listed hosts, KVR uses `https` from that header for origin checks and Secure cookies. Keep the upstream on a trusted network and restrict access to the proxy. Before allowing public traffic, enable **APP_TOKEN** in Settings if you want to limit signups.

### Docker Compose only

| Variable | What it controls | Default |
| --- | --- | --- |
| `KVR_IMAGE` | Docker image and version | `kvr:local` for a source build |
| `KVR_HOST_PORT` | Port you open in your browser | Same as `KVR_PORT` |
| `KVR_CONFIG_HOME` | Settings directory inside the container | `/state/config` |
| `KVR_DATA_HOME` | Data directory inside the container | `/state/data` |

Keep container paths under `/state` so your files survive container replacement. Compose publishes the port only on `127.0.0.1`.

[Full user guide](docs/guide.md) · [Storage and upgrades](docs/storage.md)
