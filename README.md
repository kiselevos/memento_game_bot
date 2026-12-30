# 📸 Memento Game Bot

[![CI](https://github.com/kiselevos/memento_game_bot/actions/workflows/ci.yaml/badge.svg?branch=bot/V2)](https://github.com/kiselevos/memento_game_bot/actions/workflows/ci.yaml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql)

**English** | [Русский](README.ru.md)

A Telegram bot for a group photo game you play during video calls.

Memento keeps the conversation going. The bot posts a prompt, players send a photo from their gallery, and then the group sees all the photos anonymously, talks about them and votes for the best one.

Try it: [@memento_game_bot](https://t.me/memento_game_bot?start=github) · [About the game](ABOUT.md) · [Privacy policy](PRIVACY.md)

This is a pet project that runs in production. It focuses on clean layering, explicit state management and safe concurrency.

---

## Tech stack

- **Go 1.26**
- **Telebot v3** for the Telegram Bot API (long polling)
- **PostgreSQL 16** through `database/sql` and the **pgx** driver, with hand-written SQL and no ORM
- **goose** for SQL migrations
- **log/slog** for structured logging (text locally, JSON in prod) and error alerts to the admin in Telegram
- **Docker**, **Docker Compose**, **Makefile**
- **Testing:** unit and integration tests for the game logic, plus repository tests against a real PostgreSQL started by **testcontainers-go**
- **GitHub Actions** CI: `go vet`, `go fmt`, tests

## Key technical features

- **Actor per chat.** Each group chat gets its own goroutine with an inbox channel. Every change to a game session goes through that actor, so the in-memory state has no data races and needs no locks.
- **Finite state machine** for the round lifecycle: `waiting → round_start → voting → waiting`. Invalid commands, such as voting before a round has started, are rejected at the domain level.
- **Layered architecture:** `handlers` (Telegram transport) → `game` (domain logic and in-memory state) → `repositories` (PostgreSQL). The domain defines the interfaces it needs (`StatsRecorder`, `TaskStore`) and repositories implement them. Tests use fakes in their place.
- **Graceful degradation.** Stats writes are best-effort and never break the game. If the DB is unavailable, tasks load from a local JSON fallback and the admin gets an alert.
- **Host role.** The player who starts a game becomes its host. Only the host can start rounds, open or close voting and end the game. The host or a chat admin can restart a game, so friends aren't stuck if the host disappears.
- **Two languages (RU/EN), chosen per chat.** One group can play in Russian and another in English. On first contact the bot guesses from the sender's Telegram language and shows language buttons, `/language` switches it later. The choice is stored in the `chats` table, and tasks are stored per language.
- **Anonymous voting.** The bot deletes each submitted photo from the chat. It later re-posts all photos in random order by Telegram `file_id`. Photos are never downloaded or stored.
- **Graceful shutdown** on `SIGINT`/`SIGTERM`, a DB connection retry loop, and a poller middleware that drops updates older than N seconds after downtime.

## How a game works

```mermaid
stateDiagram-v2
    [*] --> waiting: /startgame
    waiting --> round_start: /newround
    round_start --> round_start: /newround (change task)
    round_start --> voting: /vote
    voting --> waiting: /finishvote
    round_start --> waiting: 3h of silence
    voting --> round_start: /newround (auto-finishes voting)
```

1. Add the bot to a group and **make it an admin**. It needs admin rights to see and delete players' photos.
2. `/startgame`: the sender becomes the host.
3. `/newround`: the bot posts a task and players send photos.
4. `/vote`: the bot shows all photos in random order with vote buttons. You can't vote for your own photo.
5. `/finishvote`: round results, then the next round.
6. `/endgame`: the final score.

If everyone leaves mid-round, the round closes itself after 3 hours of silence. Unshown photos stay unseen, and the bot quietly posts the current score. The host can still continue. If nobody does, the game ends a day later.

## Commands

| Command       | Where         | Who        | Description                                             |
|---------------|---------------|------------|---------------------------------------------------------|
| `/start`      | private chat  | anyone     | Welcome message                                         |
| `/startgame`  | group         | anyone     | Start a new game. Asks for confirmation if one is running |
| `/newround`   | group         | host       | Start a new round, or swap the current task             |
| `/vote`       | group         | host       | Start voting                                            |
| `/finishvote` | group         | host       | Finish voting and show round results                    |
| `/score`      | group         | anyone     | Current game score                                      |
| `/endgame`    | group         | host       | End the game and show the final score                   |
| `/language`   | anywhere      | anyone; during a game: host or chat admin | Choose the chat language (RU/EN) |
| `/feedback`   | anywhere      | anyone     | Send feedback (handled in the private chat)             |

## Getting started

### 1. Clone the repository

```bash
git clone https://github.com/kiselevos/memento_game_bot.git
cd memento_game_bot
make tidy          # or: go mod download
```

### 2. Configure the environment

```bash
cp .env.example .env
```

| Variable               | Required | Default     | Description                                                |
|------------------------|----------|-------------|------------------------------------------------------------|
| `TELEGRAM_TOKEN`       | yes      | —           | Bot token from [@BotFather](https://t.me/BotFather)        |
| `DB_USER`              | yes      | —           | PostgreSQL user                                            |
| `DB_PASSWORD`          | yes      | —           | PostgreSQL password                                        |
| `DB_NAME`              | yes      | —           | Database name                                              |
| `DB_PORT`              | yes      | —           | PostgreSQL port (usually `5432`)                           |
| `DB_HOST`              | no       | `localhost` | DB host. `postgres` when `APP_ENV=docker`. Compose sets it for the bot container |
| `APP_ENV`              | no       | `prod`      | `local`: text logs and reads `.env`. `docker`: DB host is `postgres`. Any other value: JSON logs |
| `ADMINS_ID`            | no       | —           | Comma-separated Telegram IDs that receive feedback and error alerts |
| `LOG_LEVEL`            | no       | `info`      | `debug` / `info` / `warn` / `error`                        |
| `BOT_DROP_OLD_TIMEOUT` | no       | `10s`       | Ignore messages older than this (e.g. after a restart)     |
| `BOT_FEEDBACK_TTL`     | no       | `10m`       | How long the bot waits for a feedback message              |
| `BOT_ROUND_IDLE`       | no       | `3h`        | An open round closes itself after this long with no game activity |
| `DB_MAX_ATTEMPTS`, `DB_DELAY_CONNECTION` | no | `5`, `2s` | DB connection retry policy                      |

### 3. Start PostgreSQL and run migrations

```bash
make db-up
```

This creates the `memento_network` Docker network, starts PostgreSQL and applies goose migrations in a one-off container. Migrations also seed the initial task list.

<details>
<summary>Without make</summary>

```bash
docker network create memento_network   # required once: the network is declared as external
docker compose -f docker-compose.db.yml up -d
```
</details>

### 4. Run the bot

```bash
# locally (APP_ENV=local, the DB runs in Docker)
make run

# or in Docker
make bot-up

# or the whole stack at once (DB + migrations + bot)
make up
```

## Make targets

```bash
make help       # list all targets
make tidy       # go mod tidy && go mod download
make run        # run the bot locally
make db-up      # start PostgreSQL and apply migrations
make migrate    # apply migrations manually
make db-stop    # stop PostgreSQL (data is kept)
make db-down    # remove PostgreSQL together with its data
make bot-up     # build and start the bot container
make up / stop / down   # the whole stack
make logs-bot / logs-db # follow logs
make lint       # go fmt + go vet
make test-all   # all tests (Docker must be running: repository tests use testcontainers)
```

## Testing

```bash
go test ./internal/game/...           # domain logic: FSM, session, manager, full game flow
go test -race ./internal/game/...     # also checks the actor model for data races
go test ./internal/repositories/...   # SQL against a real PostgreSQL in a container
```

## Project structure

```
memento_game_bot/
├── cmd/main.go                 # entry point: config, DI wiring, graceful shutdown
├── assets/                     # fallback task lists per language, embedded into the binary
│   ├── tasks.ru.json
│   └── tasks.en.json
├── internal/
│   ├── config/                 # env-based configuration
│   ├── db/                     # PostgreSQL connection with retries
│   ├── bot/                    # rendering helpers
│   │   └── middleware/         # OnlyHost, PrivateOnly, admin checks, old-update filter
│   ├── botinterface/           # interface over *telebot.Bot (for testability)
│   ├── handlers/               # Telegram handlers: game, round, photo, vote, score, feedback, language
│   ├── i18n/                   # all user-facing texts (ru.go, en.go) and language detection
│   ├── chatlang/               # per-chat language with in-memory cache
│   ├── game/                   # domain: GameManager, chat actors, GameSession, FSM + tests
│   ├── repositories/           # SQL repositories and stats Recorder + testcontainers tests
│   ├── feedback/               # per-user feedback waiting state with TTL
│   ├── logging/                # slog setup and Telegram admin notifier
│   ├── models/                 # shared models (Task)
│   └── tasks/                  # JSON task loader and shuffling
├── migrations/                 # goose SQL migrations (schema + seed tasks)
├── .github/workflows/ci.yaml   # CI: lint + tests
├── Dockerfile                  # multi-stage build → alpine
├── docker-compose.db.yml       # PostgreSQL + goose migrations
├── docker-compose.yml          # bot container
└── Makefile
```

## 📬 Feedback

Want to suggest a task, report a bug or just say thanks?
Use `/feedback` in the bot or reach me on Telegram: [@kiselevos](https://t.me/kiselevos)
