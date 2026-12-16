# Publishing KVR

[CI](../.github/workflows/ci.yml) tests pull requests and pushes to `main` or `master`. [Release](../.github/workflows/release.yml) runs on pushed `v*` tags. Both call the same [read-only verification workflow](../.github/workflows/verify.yml) on their own commit. This checks even a tag that points to a commit outside the default branch.

Only the release job receives write permission and Docker Hub credentials. It runs after verification and publishes stable version tags. Neither workflow deploys the application. Updating a running instance is a manual operation.

Standard GitHub-hosted Linux runners are free for public repositories. Private repositories use the account's included allowance, so check [GitHub Actions billing](https://docs.github.com/en/billing/concepts/product-billing/github-actions) and set a spending limit if needed.

## One-time setup

1. Create an empty GitHub repository. Push this commit and allow GitHub Actions to run the pinned actions in the workflow. The release job requests `contents: write` for GitHub's built-in token. No personal GitHub token is required.
2. Create the Docker Hub repository, normally `<username>/kvr`. Create a [Docker Hub access token](https://docs.docker.com/security/access-tokens/personal-access-tokens/) with read and write access. Keep the token out of Git.
3. In GitHub, open **Settings → Secrets and variables → Actions**. Add the values below.
4. Restrict creation, modification and deletion of `v*` tags to trusted maintainers using a ruleset where available. Release tags should point to reviewed commits. Enable squash merges and use Conventional Commit titles for pull requests.

| Type | Name | Value |
| --- | --- | --- |
| Repository variable | `DOCKERHUB_USERNAME` | Docker Hub login, in lowercase |
| Repository secret | `DOCKERHUB_TOKEN` | Docker Hub access token |
| Optional repository variable | `DOCKERHUB_IMAGE` | Lowercase `namespace/repository` without host or tag. Defaults to `<username>/kvr`. |

For an empty remote, replace the owner and repository below. The workflow supports either default branch name.

```sh
git remote add origin git@github.com:OWNER/kvr.git
git push -u origin HEAD
```

## Publish

Use a new stable tag in the form `vMAJOR.MINOR.PATCH`. The workflow keeps the leading `v`. It never moves a `latest` image tag. There is no automatic version bump. Update the image examples in [README.md](../README.md) and [.env.example](../.env.example) to match the new tag before publishing.

```sh
git tag -a v1.2.3 -m "Release v1.2.3"
git push origin v1.2.3
```

The example publishes a GitHub Release named **KVR v1.2.3** and a Docker Hub image named `<username>/kvr:v1.2.3`. The release contains SHA256SUMS and six archives for Linux, macOS and Windows on AMD64 and ARM64 (`tar.gz` containing `kvr` for Linux and macOS, `zip` containing `kvr.exe` for Windows). macOS and Windows builds are unsigned. The multi-platform image contains the corresponding Linux executable from those same builds.

The workflow creates a draft on GitHub, uploads verified assets, pushes the Docker manifest, then publishes the draft. Release notes list every commit from the previous published stable release up to and including the tagged commit. Each entry links the commit and shows its subject and GitHub `@username` (falling back to the Git author name). The first release covers the entire history. Baseline selection ignores drafts, prereleases and tags outside the `vMAJOR.MINOR.PATCH` form. Only releases whose commits are reachable from the tag qualify. The notes end with the container image reference. The two services cannot publish atomically. If the push fails, fix the credentials or permissions and rerun the failed job for the same unchanged tag. A rerun refreshes the draft notes and assets and refuses to replace a published release. If Docker succeeded and only final publication failed, verify the draft and publish it in GitHub. Never reuse a released tag for different code.

## Check locally without publishing

```sh
mise run check
mise run smoke
bash scripts/package.sh v0.0.0
bash tests/release.sh v0.0.0
bash tests/release-notes.sh
docker buildx build --platform linux/amd64,linux/arm64 \
  --build-context binaries=dist/bin --output type=local,dest=dist/images .
```

The local commands create no Git tag in this repository. All package output stays under ignored `dist/`. The release notes test builds a throwaway repository in a temporary directory and works offline. The regular Dockerfile also builds directly from source without the named context.

## Deploy a pinned image

Set `KVR_IMAGE=yourname/kvr:v1.2.3` in the Compose project's local `.env` file. Back up the volume using the [backup instructions](storage.md#docker-compose) before upgrading.

```sh
docker compose pull kvr
docker compose up -d --no-build --wait
```
