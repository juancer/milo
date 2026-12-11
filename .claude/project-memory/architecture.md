# Architecture

STACK DEVIATION: backend is Go (not FastAPI), database is SQLite via modernc.org/sqlite with plain SQL migrations (not PostgreSQL/SQLAlchemy/Alembic), no Expo mobile app. Deliberate: single static binary on a Raspberry Pi. Do not migrate without asking the owner.
- Frontend is Astro (compliant), pnpm (compliant, installed from its checksum-verified release binary in `deploy/Dockerfile.node`). No uv/Python in the app (only `scripts/wakeword` helper; UNKNOWN: its language/deps not inspected).

## Stack
- Go 1.27 (`go.mod`), pure Go, no CGO. Deps: modernc.org/sqlite, go-gpiocdev, golang.org/x/crypto, go-mp3, golang-ical, rrule-go.
- Admin UI: `web/admin`, Astro ^7 + TypeScript ^7, built to static files and embedded with `go:embed` into the binary. pnpm 12.x (`packageManager` field).
- Audio via `arecord`/`aplay`/opus tools with fixed arguments; Wi-Fi via `nmcli`; Spotify Connect via supervised external receiver.
- Targets: linux/arm64, linux/armv7 and linux/amd64 (x86_64 mini-PC, no GPIO buttons) (`dist/milo-linux-*`), systemd unit in `systemd/milo.service`.

## Commands (everything runs in Docker; host needs only Docker + Compose)
- `make test`: go vet + go test (`./cmd/... ./internal/... ./web/... ./systemd/...`) in the Go container.
- `make web-deps` (`pnpm install --frozen-lockfile`), `make web-build` (`pnpm run build`).
- `make build-arm64` / `make build-armv7` / `make build-amd64`: UI build then cross-compile, `-trimpath`, version via ldflags.
- `make dev` (Milo on :8080 with mock hardware + simulator :8090), `make dev-fresh` (wipes dev data, first-run onboarding), `make web-dev` (Astro :4321), `make shell`, `make clean`.
- UI checks (in the node container): `pnpm run check` (tsc), `pnpm run check:i18n` (catalog consistency).
- `web/admin/dist` needs only `.gitkeep` for Go to compile, so Go tests do not need Node.

## Layout
- `cmd/milo` (CLI: run, install, keygen, admin-password, admin-reset, backup, restore, service control), `cmd/milo-sim` (simulator).
- `internal/`: store (only package touching SQLite; embedded transactional migrations `0001`..`0015`), secrets (XChaCha20-Poly1305 vault), permissions, audit, features (lifecycle), auth (Argon2id, sessions, throttling), backup, system (MILO_* config, logging, install), web (admin API + embedded UI), i18n, gpio, audio, buttons, actions (Action Engine, central security boundary), app (assembly), telegram, schedules, notifications, assistant, openrouter, speech, skills, wakeword, wifi, moderation, voices.
- `deploy/` (Dockerfile.dev, docker-compose.yml, `pi/` self-update script + systemd timer), `docs/` (architecture, security, development, i18n, etc.; good source of detail), `scripts/wakeword`.
- Flow: Hardware -> Events -> Actions -> Features -> SQLite (source of truth). Hardware, transport, AI provider, actions, features, config, persistence and UI stay independent.

## Key decisions
- One SQLite connection serialises writes; WAL + synchronous=NORMAL. A DB newer than the binary is refused (no downgrade damage).
- Master key at `/etc/milo/master.key` (root 0600) via systemd LoadCredential; canary secret detects key mismatch.
- First admin is created in the browser (`POST /api/setup`, once, atomic, then 409); no default credentials.
- Buttons hold no logic: press -> (action, params) from SQLite -> Action Engine, same path as Telegram commands and LLM tool calls.
- `MILO_HARDWARE=mock` swaps GPIO/audio for in-memory mocks (also used by tests) and adds a Simulator tile.
- Frontend CSP is `default-src 'self'`: no inline scripts/styles, no third-party assets; render dynamic text with `textContent`, never `innerHTML`.
- UI: tile Home + modal sheets routed by URL hash; one module per section in `src/scripts/views/`; design only in `src/styles/`.

## Tests
- Go `testing`, files `*_test.go` next to the code; real SQLite in temp dirs, mocks for hardware. Shell test for updater: `deploy/pi/milo-update_test.sh`.
- Recent history shows flaky-test fixes (clock-dependent time test, receiver restart race): avoid wall-clock and timing dependence in tests.

## CI / release / deploy
- `.github/workflows/ci.yml`: on PR to main, `make web-build test test-race build-arm64 build-armv7 build-amd64`. `test-race` runs `go test -race` with CGO enabled (adds ~3 min); the telegram test helper `eventually` waits up to 15s for slow race runs.
- `.github/workflows/release.yml`: on push to main, same build, then republishes rolling prerelease `latest` with binaries, SHA256SUMS and commit.txt.
- Devices poll that release (`deploy/pi/milo-update.sh` + timer); nothing connects to devices. Not one of the owner's autodeploy servers.
- Remote: github.com/juancer/milo (personal, not Aily-Labs): `learnings.md` may be committed. Not a team repo: main + short-lived branches/PRs (history shows PR-per-change).

## Conventions
- Commit messages: English, imperative, PR number suffix. Code, docs and strings in English; UI strings via translation keys.
- `graphify-out/`, `dist/`, `.pnpm-store/` are git-ignored.

## UNKNOWN
- Language/deps of `scripts/wakeword` helper.
- Whether branch protection / delete-branch-on-merge is enabled on the GitHub repo.
