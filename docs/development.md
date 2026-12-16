# Developing KVR

## Build and check

From the repository root, use [mise](https://mise.jdx.dev/) to install the pinned toolchain and run the checks.

```sh
mise trust
mise install
mise exec -- hk install --mise
mise run build
mise run check
mise exec -- hk run pre-commit --all
mise run smoke
mise run dev
```

Use `mise run dev` for isolated data under `.dev/`. The smoke test uses Bash, curl and jq. With Playwright and its Chromium installed, run `KVR_BROWSER=1 mise run smoke` to test both directions and modes in an isolated browser. Run `hk run pre-commit` to check staged changes.

The build uses Node to compile the Vue 3 client with Vite, Tailwind CSS and VueUse, and Go to embed it. Only the resulting `kvr` executable is needed at runtime.

Run `mise run sqlc` after editing the SQL in `internal/store/sqlc`, because that step rewrites the committed Go in `internal/store/db`. Ordinary builds need no code generation.

## Build without mise

Use the Go and Node versions in [mise.toml](../mise.toml) and run these commands from the repository root.

```sh
npm --prefix web ci
npm --prefix web run build
CGO_ENABLED=0 go build -trimpath -o kvr ./cmd/kvr
```

See [Architecture](../ARCHITECTURE.md) and [Publishing KVR](releasing.md).

## Regenerate README screenshots

Run these commands from the repository root with the pinned Node version.

```sh
mise run build
npm install --prefix .dev/browser --no-fund --no-audit playwright@1.66.0
.dev/browser/node_modules/.bin/playwright install --only-shell chromium
NODE_PATH="$PWD/.dev/browser/node_modules" node scripts/screenshots.cjs
```

Set `CHROMIUM_PATH` to use an existing Chromium executable. The script starts KVR on a temporary loopback port, stops it to populate a disposable SQLite database, then captures the real interface in Chromium. It uses synthetic review history, a fixed browser date and silent speech playback. It replaces the eight PNG files under [docs/screenshots](screenshots/) after all captures succeed. Review the images before committing them.
