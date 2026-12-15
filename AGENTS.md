# AGENTS.md

## Toolchain and verification

mise pins Go, Node, hk and golangci-lint with `CGO_ENABLED=0`. Verify with `mise run check` (lint plus tests), `mise run smoke` for the end-to-end API, and `hk run pre-commit` for staged changes.

## Single binary with Vue assets

The Go executable embeds `web/dist` through `web/assets.go`. Run `mise run web` before any direct `go build` or `go test`. The mise build, dev, test and lint tasks already depend on it. Rebuild after changing anything under `web/`. Treat `web/dist` as disposable generated output.

## Data protection and isolated tests

The active database can come from flags, KVR_DB or config.toml. Use isolated paths for development and tests. `mise run test` uses a throwaway XDG root and unsets `KVR_DB`, and `mise run dev` confines state to `.dev/`. Follow the same isolation for ad-hoc runs. Run only one instance per SQLite file and stop KVR before copying a database.

## Commits and releases

Use a single Conventional Commit per requested change set. A branch push runs CI. Only push a new `vMAJOR.MINOR.PATCH` tag when the user explicitly requests a release. Never move a published tag. Deployment is manual.

## Deeper docs

Before changing storage, scheduling, HTTP routes or package boundaries, read [ARCHITECTURE.md](ARCHITECTURE.md).

For release, packaging or CI workflow tasks, read [docs/releasing.md](docs/releasing.md).
