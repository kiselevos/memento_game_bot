# 📸 Memento Game Bot

[![CI](https://github.com/kiselevos/memento_game_bot/actions/workflows/ci.yaml/badge.svg?branch=bot/V2)](https://github.com/kiselevos/memento_game_bot/actions/workflows/ci.yaml)
![Go](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql)

[English](README.md) | **Русский**

Telegram-бот для групповой фото-игры во время видеозвонков.

Memento помогает оживить разговор: бот присылает задание, участники отправляют фото из галереи, затем все видят фото анонимно, обсуждают истории и голосуют за лучший ответ.

Попробовать: [@memento_game_bot](https://t.me/memento_game_bot?start=github) · [Об игре](ABOUT.md) · [Политика конфиденциальности](PRIVACY.md)

Pet-проект, работающий в проде. Фокус на чистых слоях, явном управлении состоянием и безопасной конкурентности.

---

## Технологический стек

- **Go 1.26**
- **Telebot v3** — работа с Telegram Bot API (long polling)
- **PostgreSQL 16** через `database/sql` и драйвер **pgx**, SQL написан вручную, без ORM
- **goose** — SQL-миграции
- **log/slog** — структурированные логи (text локально, JSON в проде) и алерты об ошибках админу в Telegram
- **Docker**, **Docker Compose**, **Makefile**
- **Тесты:** unit- и интеграционные тесты игровой логики, тесты репозиториев на реальном PostgreSQL через **testcontainers-go**
- **GitHub Actions** CI: `go vet`, `go fmt`, тесты

## Ключевые технические особенности

- **Actor-per-chat.** Каждый групповой чат обслуживает своя горутина с каналом-inbox. Все изменения игровой сессии идут через этого актора, поэтому в in-memory состоянии нет гонок и не нужны блокировки.
- **FSM** управляет жизненным циклом раунда: `waiting → round_start → voting → waiting`. Недопустимые команды, например голосование до начала раунда, отсекаются на уровне домена.
- **Слоистая архитектура:** `handlers` (транспорт Telegram) → `game` (доменная логика и in-memory состояние) → `repositories` (PostgreSQL). Домен объявляет нужные ему интерфейсы (`StatsRecorder`, `TaskStore`), репозитории их реализуют, в тестах вместо них подставляются фейки.
- **Graceful degradation.** Запись статистики идёт по принципу best-effort и никогда не ломает игру. Если БД недоступна, задания берутся из локального JSON, а админ получает алерт.
- **Роль ведущего.** Тот, кто запустил игру, становится ведущим. Только он запускает раунды, открывает и закрывает голосование и завершает игру. Перезапустить игру может ведущий или админ чата, чтобы компания не зависела от пропавшего ведущего.
- **Два языка (RU/EN), выбор на уровне чата.** Одна группа может играть на русском, другая на английском. При первом обращении бот угадывает язык по Telegram отправителя и показывает кнопки выбора, позже язык меняется командой `/language`. Выбор хранится в таблице `chats`, задания хранятся по языкам.
- **Анонимное голосование.** Бот удаляет присланное фото из чата. Потом он публикует все фото заново в случайном порядке по Telegram `file_id`. Фото не скачиваются и не хранятся.
- **Graceful shutdown** по `SIGINT`/`SIGTERM`, ретраи подключения к БД и poller-middleware, который отбрасывает апдейты старше N секунд после простоя.

## Как проходит игра

```mermaid
stateDiagram-v2
    [*] --> waiting: /startgame
    waiting --> round_start: /newround
    round_start --> round_start: /newround (сменить задание)
    round_start --> voting: /vote
    voting --> waiting: /finishvote
    round_start --> waiting: 3 часа тишины
    voting --> round_start: /newround (голосование завершается автоматически)
```

1. Добавьте бота в группу и **назначьте администратором**. Права админа нужны, чтобы бот видел и удалял фото игроков.
2. `/startgame`: отправитель становится ведущим.
3. `/newround`: бот присылает задание, игроки отправляют фото.
4. `/vote`: бот показывает все фото в случайном порядке с кнопками голосования. За своё фото голосовать нельзя.
5. `/finishvote`: результаты раунда, дальше новый раунд.
6. `/endgame`: финальный счёт.

Если все разошлись посреди раунда, через 3 часа тишины он закроется сам. Непоказанные фото никто не увидит, а бот без звука пришлёт текущий счёт. Ведущий может продолжить игру. Если этого не сделать, ещё через сутки она завершится.

## Команды

| Команда       | Где           | Кто       | Описание                                                 |
|---------------|---------------|-----------|----------------------------------------------------------|
| `/start`      | личка         | любой     | Приветствие                                              |
| `/startgame`  | группа        | любой     | Начать новую игру. Если игра уже идёт, бот спросит подтверждение |
| `/newround`   | группа        | ведущий   | Новый раунд или смена текущего задания                   |
| `/vote`       | группа        | ведущий   | Начать голосование                                       |
| `/finishvote` | группа        | ведущий   | Завершить голосование и показать итоги раунда            |
| `/score`      | группа        | любой     | Текущий счёт игры                                        |
| `/endgame`    | группа        | ведущий   | Завершить игру и показать финальный счёт                 |
| `/language`   | где угодно    | любой; во время игры: ведущий или админ чата | Выбрать язык чата (RU/EN) |
| `/feedback`   | где угодно    | любой     | Оставить отзыв (сам отзыв пишется в личке)               |

## Запуск

### 1. Клонируйте репозиторий

```bash
git clone https://github.com/kiselevos/memento_game_bot.git
cd memento_game_bot
make tidy          # или: go mod download
```

### 2. Настройте окружение

```bash
cp .env.example .env
```

| Переменная             | Обязательна | По умолчанию | Описание                                                  |
|------------------------|-------------|--------------|-----------------------------------------------------------|
| `TELEGRAM_TOKEN`       | да          | —            | Токен бота от [@BotFather](https://t.me/BotFather)        |
| `DB_USER`              | да          | —            | Пользователь PostgreSQL                                   |
| `DB_PASSWORD`          | да          | —            | Пароль PostgreSQL                                         |
| `DB_NAME`              | да          | —            | Имя базы                                                  |
| `DB_PORT`              | да          | —            | Порт PostgreSQL (обычно `5432`)                           |
| `DB_HOST`              | нет         | `localhost`  | Хост БД. При `APP_ENV=docker` — `postgres`. Для контейнера бота задаётся в compose |
| `APP_ENV`              | нет         | `prod`       | `local`: text-логи и чтение `.env`. `docker`: хост БД `postgres`. Любое другое значение: JSON-логи |
| `ADMINS_ID`            | нет         | —            | Telegram ID через запятую: кому приходят отзывы и алерты  |
| `LOG_LEVEL`            | нет         | `info`       | `debug` / `info` / `warn` / `error`                       |
| `BOT_DROP_OLD_TIMEOUT` | нет         | `10s`        | Игнорировать сообщения старше этого значения (например, после рестарта) |
| `BOT_FEEDBACK_TTL`     | нет         | `10m`        | Сколько бот ждёт текст отзыва                             |
| `BOT_ROUND_IDLE`       | нет         | `3h`         | Через сколько тишины в игре открытый раунд закроется сам  |
| `DB_MAX_ATTEMPTS`, `DB_DELAY_CONNECTION` | нет | `5`, `2s` | Политика ретраев подключения к БД                |

### 3. Поднимите PostgreSQL и примените миграции

```bash
make db-up
```

Команда создаст docker-сеть `memento_network`, поднимет PostgreSQL и прогонит миграции goose в одноразовом контейнере. Миграции также заливают стартовый набор заданий.

<details>
<summary>Без make</summary>

```bash
docker network create memento_network   # нужно один раз: сеть объявлена как external
docker compose -f docker-compose.db.yml up -d
```
</details>

### 4. Запустите бота

```bash
# локально (APP_ENV=local, БД в Docker)
make run

# или в Docker
make bot-up

# или весь стек сразу (БД + миграции + бот)
make up
```

## Команды Make

```bash
make help       # список всех команд
make tidy       # go mod tidy && go mod download
make run        # запустить бота локально
make db-up      # поднять PostgreSQL и применить миграции
make migrate    # прогнать миграции вручную
make db-stop    # остановить PostgreSQL (данные сохраняются)
make db-down    # удалить PostgreSQL вместе с данными
make bot-up     # собрать и запустить контейнер бота
make up / stop / down   # весь стек
make logs-bot / logs-db # логи
make lint       # go fmt + go vet
make test-all   # все тесты (нужен запущенный Docker: тесты репозиториев используют testcontainers)
```

## Тесты

```bash
go test ./internal/game/...           # доменная логика: FSM, сессия, менеджер, полный сценарий игры
go test -race ./internal/game/...     # плюс проверка actor-модели на гонки
go test ./internal/repositories/...   # SQL на реальном PostgreSQL в контейнере
```

## Структура проекта

```
memento_game_bot/
├── cmd/main.go                 # точка входа: конфиг, сборка зависимостей, graceful shutdown
├── assets/                     # запасные задания по языкам, вшиты в бинарник
│   ├── tasks.ru.json
│   └── tasks.en.json
├── internal/
│   ├── config/                 # конфигурация из env
│   ├── db/                     # подключение к PostgreSQL с ретраями
│   ├── bot/                    # хелперы рендеринга
│   │   └── middleware/         # OnlyHost, PrivateOnly, проверки прав, фильтр старых апдейтов
│   ├── botinterface/           # интерфейс над *telebot.Bot (для тестируемости)
│   ├── handlers/               # хендлеры Telegram: game, round, photo, vote, score, feedback, language
│   ├── i18n/                   # все тексты для пользователей (ru.go, en.go) и определение языка
│   ├── chatlang/               # язык каждого чата с кешем в памяти
│   ├── game/                   # домен: GameManager, акторы чатов, GameSession, FSM + тесты
│   ├── repositories/           # SQL-репозитории и Recorder статистики + тесты на testcontainers
│   ├── feedback/               # состояние ожидания отзыва с TTL
│   ├── logging/                # настройка slog и уведомления админу в Telegram
│   ├── models/                 # общие модели (Task)
│   └── tasks/                  # загрузка заданий из JSON и перемешивание
├── migrations/                 # SQL-миграции goose (схема + стартовые задания)
├── .github/workflows/ci.yaml   # CI: линт + тесты
├── Dockerfile                  # multi-stage сборка → alpine
├── docker-compose.db.yml       # PostgreSQL + миграции goose
├── docker-compose.yml          # контейнер бота
└── Makefile
```

## 📬 Обратная связь

Хотите предложить задание, сообщить об ошибке или просто сказать спасибо?
Команда `/feedback` в боте или Telegram: [@kiselevos](https://t.me/kiselevos)
