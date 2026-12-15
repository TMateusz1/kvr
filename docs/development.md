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
