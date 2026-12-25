# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.0] - 2026-12-25

### Changed

- **Breaking:** an event now goes to a single notifier instead of all of them. Events with a `discord_channel` or matching a Discord route only go to Discord; the others only go to Telegram or, when it is disabled, to the default Discord channel

## [0.2.1] - 2026-12-25

### Fixed

- A panic while sending to a Discord channel is now reported as a failed delivery instead of crashing Noticoel

## [0.2.0] - 2026-12-25

### Added

- Discord notifier: events are sent to a Discord channel webhook as an embed colored by severity (`NOTICOEL_DISCORD_ENABLED`, `NOTICOEL_DISCORD_WEBHOOK`)
- Discord routes: `config/config.yaml` can send events to different channels based on their source, category, type or severity, with one `NOTICOEL_DISCORD_WEBHOOK_<CHANNEL>` variable per channel
- `discord_channel` event field, to choose the Discord channel in the request itself instead of relying on the routes
- `NOTICOEL_INSTANCE` names the Noticoel server in every notification, e.g. to tell a local test server from production

### Changed

- Notifications now start with the event's source, followed by its repository (`metadata.repository` or `metadata.project`) when there is one
- Notifiers are now called concurrently, each limited to 8 seconds, so a slow channel no longer delays the others
- Noticoel now refuses to start if Discord is enabled without `NOTICOEL_DISCORD_WEBHOOK`

### Fixed

- A setting absent from an existing `config.yaml` now keeps its default instead of becoming empty, `0` or `false`. If your file has no `notifiers.telegram.enabled`, Telegram is now enabled as documented: set `NOTICOEL_TELEGRAM_ENABLED=false` if you don't want it

### Security

- The Telegram bot token no longer appears in the logs when a request to Telegram fails

## [0.1.4] - 2026-07-20

### Added

- [Troubleshooting guide](docs/troubleshooting.md), covering startup failures, silent notifier failures, and Docker deployment gotchas

### Changed

- **Breaking:** renamed the event API routes to `POST /api/v1/events/create` and `GET /api/v1/events/list`
- Documented the Docker Compose gotchas that come from the image having no `WORKDIR` and running as a fixed non-root UID: `NOTICOEL_DATABASE_PATH` (and a mounted `config.yaml`) need an absolute path, and a bind-mounted data directory needs a one-shot `chown` before Noticoel starts

## [0.1.3] - 2026-07-19

### Added

- Adapters for third-party webhooks — Forgejo, GitHub, GitLab, Gitea — each converting its native payload into the internal Event model behind its own `POST /api/v1/adapters/{name}` route, then flowing through the same validation, persistence and dispatch as the generic Event API
- Infrastructure configuration (server, database, which notifiers are enabled, their credentials) can now be set entirely through `NOTICOEL_*` environment variables — a Docker deployment no longer needs to mount a config file, just an `environment:` block
- `category` field on events, for grouping related event types (e.g. `billing`, `ci`)
- `Severity` type (`info`, `warning`, `error`, `critical`), validated on every event instead of an arbitrary string

### Changed

- **Breaking:** renamed the `status` event field to `severity`; it must now be one of `info`, `warning`, `error`, `critical`
- **Breaking:** renamed the `data` event field to `metadata`
- `config/config.yaml` is now optional and reserved for future business configuration; an existing pre-2.0 file (with `server:`, `database:`, `notifiers:` sections) still works as a fallback for any environment variable left unset

## [0.1.2] - 2026-07-19

### Changed

- The OCI image is now published for both `linux/amd64` and `linux/arm64`, as `ghcr.io/mzeahmed/noticoel`

## [0.1.1] - 2026-07-19

### Changed

- **Breaking:** renamed the secret environment variables: `AUTH_TOKEN` is now `NOTICOEL_AUTH_TOKEN`, `TELEGRAM_BOT_TOKEN` is now `NOTICOEL_TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID` is now `NOTICOEL_TELEGRAM_CHAT_ID`

### Fixed

- The release workflow is now allowed to push the OCI image to GHCR

## [0.1.0] - 2026-07-19

First release. Noticoel receives events over HTTP and dispatches notifications to Telegram.

### Added

- `POST /api/v1/events` to receive an event, `GET /api/v1/events` to list stored events with pagination (`limit`/`offset`)
- Bearer token authentication on the events API
- SQLite persistence via Goose migrations and sqlc-generated queries
- Telegram notifier: events are dispatched to a Telegram chat through a pluggable notifier/dispatcher
- `GET /health` and `GET /version` endpoints
- Structured logging (`log/slog`), request logging and panic recovery middleware
- Graceful shutdown
- YAML configuration, with secrets (`AUTH_TOKEN`, `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID`) read from environment variables / `.env`
- Example scripts (`send.sh`, `list.sh`) and sample event payloads
- Single-binary distribution for Linux, macOS and Windows via GoReleaser, plus an OCI image

[Unreleased]: https://github.com/mzeahmed/noticoel/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/mzeahmed/noticoel/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/mzeahmed/noticoel/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/mzeahmed/noticoel/compare/v0.1.4...v0.2.0
[0.1.4]: https://github.com/mzeahmed/noticoel/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/mzeahmed/noticoel/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/mzeahmed/noticoel/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/mzeahmed/noticoel/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/mzeahmed/noticoel/releases/tag/v0.1.0
