# MyTreeResearch

Веб-приложение для ведения личного генеалогического дерева: REST API на Go и SPA на React.
Пользователи создают дерево родственников, добавляют людей, события и фотографии, выстраивают
схему связей, смотрят статистику и таймлайн. Данные каждого пользователя изолированы.

## Содержание
- [Возможности](#возможности)
- [Технологический стек](#технологический-стек)
- [Архитектура](#архитектура)
- [Быстрый старт](#быстрый-старт)
- [Переменные окружения](#переменные-окружения)
- [Запуск в Docker](#запуск-в-docker)
- [Деплой в production](#деплой-в-production)
- [CI/CD и релизы](#cicd-и-релизы)
- [API](#api)
- [Особенности реализации](#особенности-реализации)

## Возможности
- **Аутентификация** — регистрация и вход по email/паролю, JWT в HttpOnly cookie
  (`SameSite=Strict`, `Secure` в production), bcrypt для паролей.
- **Дерево родственников** — CRUD людей, родители (отец/мать), защита от циклов,
  запрет удаления человека с детьми и корня дерева.
- **События жизни** — заметки с годом и порядком для каждого человека.
- **Фотографии людей** — загрузка JPEG/PNG/WebP, пережатие и ресайз до заданного размера.
- **Позиции узлов** — ручная раскладка дерева, сохранение координат и сброс к авто-раскладке.
- **Статистика** — количество людей, пол, статус, средняя продолжительность жизни,
  распределение по поколениям, брат/сестра/племянники/дети и т.д.
- **Таймлайн** — хронология жизни рода.
- **Экспорт и фильтры** — фильтр по ветке (отец/мать), экспорт дерева.
- **PWA** — manifest и service worker: приложение ставится на телефон и открывается офлайн
  (кэш только для статики и HTML, API не кэшируется).
- **Health-check** — `GET /health` проверяет подключение к PostgreSQL и возвращает
  `200 {"status":"ok"}` или `503`.

## Технологический стек
### Backend
- **Go 1.25**
- **HTTP-роутер** — Gin
- **PostgreSQL 15**, драйвер `jackc/pgx/v5` (`database/sql`)
- **Миграции** — `pressly/goose`, SQL-файлы встроены в бинарник через `embed`
- **JWT** — `golang-jwt/jwt/v5`, пароли — `golang.org/x/crypto/bcrypt`
- **Конфигурация** — YAML + переменные окружения (`.env` для локального запуска и Compose)
- **Логирование** — собственный логгер на `log/slog` (`pkg/logger`), вывод в stdout и/или файл
- **Изображения** — `disintegration/imaging`
- **OpenAPI** — `swaggo/swag` + `gin-swagger` (доступно только вне production)

### Frontend (`front/`)
- **React 18**
- **React Router 6** — маршрутизация и guard-компоненты
- **TanStack Query 5** — серверное состояние
- **React Hook Form + Zod** — формы и валидация
- **@xyflow/react + @dagrejs/dagre** — граф дерева и автоматическая раскладка
- **html-to-image** — экспорт дерева в картинку
- **Сборка** — собственный скрипт на `esbuild`: `npm run build` собирает `front/dist`

### Инфраструктура
- **Docker** — два образа: `backend` (Go) и `frontend` (nginx со SPA и reverse-proxy)
- **Docker Compose** — dev (`docker-compose.yml`) и prod (`docker-compose.prod.yml`)
- **GitHub Actions** — CI (lint/test/build), релиз-пайплайн (GHCR + GitHub Release),
  очистка старых версий пакетов
- **Dependabot** — обновления Go, npm, Docker и GitHub Actions

## Архитектура
Слоистое разделение (Clean Architecture):

- **Delivery** (`internal/delivery`) — HTTP-слой: роутер, middleware (auth, CORS, логирование
  запросов), обработчики (`handlers/*`), маппинг ошибок (`httperrors`).
- **Usecases** (`internal/usecases/*`) — бизнес-логика и координация репозиториев.
- **Repository** (`internal/repository/*`) — доступ к PostgreSQL; миграции —
  `internal/repository/db/migrations/*.sql`.
- **Domain** (`internal/domain`) — модели предметной области, валидация, расчёт статистики.
- **Image store** (`internal/imagestore`) — сохранение и удаление фото людей.
- **App** (`internal/app`) — сборка зависимостей вручную (handlers → usecases → repositories).
- **Frontend** (`front/src`) — SPA: `pages/` (экраны), `components/` (UI-компоненты),
  `api/` (HTTP-клиент), `hooks/`, `utils/` (раскладка и фильтрация дерева).

Точка входа backend — `cmd/main.go`: загрузка конфигурации, подключение к БД, авто-миграции,
запуск HTTP-сервера и graceful shutdown по `SIGINT`/`SIGTERM`.

## Быстрый старт

### Предварительные требования
- Go 1.25+
- Node.js 22+ (для локальной сборки фронтенда)
- Docker и Docker Compose (для БД и запуска всего стека в контейнерах)
- `make` — опционально (Linux/macOS)

### Подготовка окружения
```bash
cp .env.example .env
```

Заполните `.env`:

- `DB_PASSWORD` — пароль PostgreSQL (обязателен, минимум для prod — сгенерируйте надёжный);
- `JWT_SECRET` — обязателен, **не короче 32 символов** (в production — от 64).

Генерация секретов:
```bash
# Linux/macOS
openssl rand -base64 48

# PowerShell
[Convert]::ToBase64String((1..48 | ForEach-Object { Get-Random -Maximum 256 }))
```

### Вариант 1. Всё в Docker (рекомендуется)
```bash
docker compose up --build
```
Поднимаются `postgres`, `backend` (порт `8080`) и `frontend` (nginx, порт `5173`).
Откройте http://localhost:5173 — фронтенд проксирует `/api`, `/uploads` и `/health` на backend.
PostgreSQL доступен на `localhost:5432` (порт можно изменить через `POSTGRES_PORT`).

Только база данных (для запуска приложения вне Docker):
```bash
docker compose up -d postgres
```

### Вариант 2. Backend локально
Когда PostgreSQL уже запущен в Docker (порт `5432`, см. `config.yaml`):
```powershell
$env:DB_PASSWORD="changeme"
$env:JWT_SECRET="<секрет минимум 32 символа>"
go run ./cmd/main.go
```
При старте применяются миграции, сервер слушает `:8080`. Проверка:
`curl http://localhost:8080/health`. Swagger доступен на http://localhost:8080/swagger/index.html
(только при `SERVER_MODE=development`).

### Вариант 3. Frontend локально
```bash
cd front
npm ci
npm run dev
```
`npm run dev` поднимает dev-сервер на http://localhost:5173 и проксирует `/api`, `/uploads`
и `/health` на `http://localhost:8080` (адрес задаётся переменной `BACKEND` в `scripts/dev.js`).
Production-сборка: `npm run build`, предпросмотр: `npm run preview` (http://localhost:4173).

### Команды Makefile
```bash
make run      # go run ./cmd/main.go
make build    # CGO_ENABLED=0 go build -> bin/server
make test     # go test ./... -race -coverprofile=coverage.out
make swag     # перегенерировать docs/swagger.*
make tidy     # go mod tidy
make clean    # удалить bin/, uploads/, logs/, coverage.out
```

## Переменные окружения
Значения по умолчанию заданы в `config.yaml`; переменные окружения имеют приоритет.

| Переменная | По умолчанию | Описание |
|---|---|---|
| `CONFIG_PATH` | `./config.yaml` | Путь к YAML-конфигу |
| `SERVER_PORT` | `8080` | Порт HTTP-сервера |
| `SERVER_MODE` | `development` | `development` или `production` |
| `DB_PASSWORD` | — | **Обязателен**. Пароль БД |
| `DATABASE_HOST` | `localhost` | Хост PostgreSQL |
| `DATABASE_PORT` | `5432` | Порт PostgreSQL |
| `DATABASE_USER` | `mytreeresearch` | Пользователь БД |
| `DATABASE_NAME` | `mytreeresearch` | Имя БД |
| `DATABASE_SSLMODE` | `disable` | Режим SSL для `pgx` |
| `JWT_SECRET` | — | **Обязателен**, минимум 32 символа |
| `JWT_TTL_HOURS` | `8` | Время жизни токена |
| `JWT_COOKIE_NAME` | `access_token` | Имя cookie |
| `UPLOADS_BASE_DIR` | `./uploads` | Каталог загрузок (в контейнере `/app/uploads`) |
| `LOGGER_LEVEL` | `INFO` | `DEBUG`, `INFO`, `WARN`, `ERROR` |
| `LOGGER_OUTPUT` | `stdout` | `stdout`, `file` или `both` |
| `LOGGER_FILE_PATH` | `./logs/app.log` | Файл логов (если `LOGGER_OUTPUT` — `file`/`both`) |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:5173` | Список разрешённых origin через запятую |

Для Docker Compose дополнительно используются: `DB_USER`, `DB_NAME`, `POSTGRES_USER`,
`POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_PORT`, `HTTP_PORT` (prod), `IMAGE_PREFIX`
и `IMAGE_TAG` (prod). Полный шаблон — в `.env.example`.

## Запуск в Docker
- `Dockerfile` — многоступенчатая сборка backend: `golang:1.25-alpine` → `alpine:3.21`,
  статический бинарник (`CGO_ENABLED=0`), запуск от непривилегированного пользователя (`app`, UID `10001`).
- `front/Dockerfile` — сборка SPA на `node:22-alpine` → раздача через `nginx:1.27-alpine`.
- `front/nginx.conf.template` — SPA-fallback (`try_files ... /index.html`), gzip, security-заголовки,
  проксирование `/api/`, `/uploads/` и `/health` на backend. Адрес backend задаётся переменной
  `BACKEND_UPSTREAM` (по умолчанию `http://backend:8080`) и подставляется при старте nginx.
- Лимит тела запроса в nginx — `8m`, в приложении — `uploads.max_size_mb` (5 МБ).
- Данные вынесены в тома: `pgdata` (БД), `uploads` (фото), `logs` (логи).

Оба compose-файла имеют сходную структуру: `postgres` с healthcheck → `backend` (ждёт
готовности БД, имеет healthcheck) → `frontend` (ждёт `healthy` backend).

## Деплой в production
Production-конфигурация — `docker-compose.prod.yml`. Образы собираются в CI и публикуются в
GitHub Container Registry, поэтому на сервере не нужен Go/Node — только Docker и Compose.

### 1. Требования на сервере
- Linux-сервер с Docker Engine 24+ и Docker Compose v2 (`docker compose version`).
- Домен (по желанию) и TLS-терминатор перед контейнером `frontend` (например,
  Caddy/nginx/Traefik или cloud LB). Альтернатива — управляемый PostgreSQL.

### 2. Первичная настройка
```bash
# на сервере
git clone https://github.com/<owner>/my_tree_research.git /opt/my-tree-research
cd /opt/my-tree-research
cp .env.example .env
```

Отредактируйте `.env`:
```dotenv
IMAGE_PREFIX=ghcr.io/<owner>          # owner в нижнем регистре
IMAGE_TAG=v0.1.0
HTTP_PORT=80

SERVER_MODE=production
LOGGER_OUTPUT=stdout
LOGGER_LEVEL=INFO
CORS_ALLOWED_ORIGINS=https://your-domain.example

POSTGRES_PASSWORD=<strong-password>
DB_PASSWORD=<strong-password>
DB_USER=mytreeresearch
DB_NAME=mytreeresearch
JWT_SECRET=<random-at-least-64-chars>
```

- `JWT_SECRET` генерируйте как минимум 64 случайных символа; никогда не коммитьте `.env`.
- Cookie в production всегда `Secure`, поэтому сайт должен открываться по HTTPS. Если TLS
  терминируется на внешнем прокси, убедитесь, что браузер приходит к вам по HTTPS.
- Если GHCR-пакеты приватные, один раз выполните на сервере:
  `echo <GITHUB_TOKEN> | docker login ghcr.io -u <github-username> --password-stdin`
  (токен с правом `read:packages`). Публичные пакеты логин не требуют.

### 3. Запуск
```bash
docker compose --env-file .env -f docker-compose.prod.yml pull
docker compose --env-file .env -f docker-compose.prod.yml up -d
```

Проверьте:
```bash
curl -f http://localhost/health           # {"status":"ok"}
curl -f http://localhost/healthz          # ok (nginx)
docker compose --env-file .env -f docker-compose.prod.yml ps
```
Миграции применяются автоматически при старте `backend` (goose). Swagger в production
отключён. Статика раздаётся nginx, `/api/` и `/uploads/` проксируются на backend.

### 4. Обновление
```bash
# выберите нужный тег в .env (IMAGE_TAG=v0.2.0) и перезапустите
docker compose --env-file .env -f docker-compose.prod.yml pull
docker compose --env-file .env -f docker-compose.prod.yml up -d
docker image prune -f
```

### 5. Откат
Укажите предыдущий `IMAGE_TAG` в `.env` и повторите `pull` + `up -d`. Миграции goose
обратно не откатываются автоматически — перед обновлением с миграциями делайте бэкап.

### 6. Бэкапы и обслуживание
```bash
# бэкап базы
docker compose --env-file .env -f docker-compose.prod.yml exec -T postgres \
  pg_dump -U mytreeresearch mytreeresearch | gzip > backup-$(date +%F).sql.gz

# бэкап загрузок (том uploads)
docker run --rm -v my_tree_research_uploads:/data -v "$PWD":/backup alpine \
  tar czf /backup/uploads-$(date +%F).tar.gz -C /data .
```
Восстановление выполняется вручную: `gunzip -c backup.sql.gz | docker compose ... exec -T postgres psql -U mytreeresearch -d mytreeresearch`.
Настройте регулярный бэкап (cron/systemd) на внешнее хранилище.

## CI/CD и релизы
- **`.github/workflows/ci.yml`** — на push/PR в `master`: `gofmt`, `go vet`, `go test -race`,
  сборка backend, `npm ci` + сборка frontend, проверочная сборка обоих Docker-образов.
- **`.github/workflows/release.yml`** — запускается по push тега `vX.Y.Z` (или вручную через
  `workflow_dispatch`): тесты → публикация `my-tree-research-backend` и
  `my-tree-research-frontend` в GHCR с тегами `X.Y.Z`, `X.Y`, `sha-<short>`, `latest` →
  GitHub Release с автоматически сгенерированными notes и текстом из `Changelog.md`.
- **`.github/workflows/docker-cleanup.yml`** — еженедельно удаляет старые версии пакетов GHCR
  (оставляет последние 20 тегов и `latest`/`sha-*`).
- **`.github/dependabot.yml`** — недельные PR для Go, npm, Docker и GitHub Actions.

Подробный пошаговый процесс релиза — в `Release.md`, история изменений — в `Changelog.md`.

## API
Базовый префикс — `/api/v1`:
- `/public/auth/register`, `/public/auth/login` — регистрация и вход;
- `/private/...` — защищённые эндпоинты (cookie `access_token`): `auth/logout`, `me`,
  `people`, `people/{id}/events`, `events/{id}`, `people/{id}/photo`, `statistics`, `positions`.
- `/health` — health-check (БД + сервер).
- `/uploads/...` — раздача фото.
- `/swagger/index.html` — Swagger UI (только в `development`).

OpenAPI-спецификация: `docs/swagger.yaml` и `docs/swagger.json`.
Перегенерация аннотаций:
```bash
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/main.go -o docs --ot json,yaml --parseInternal --parseDependency \
  --exclude front,docs
```
Все защищённые запросы работают с cookie; клиент фронтенда (`front/src/api/client.js`)
отправляет запросы с `credentials: 'include'`.

## Особенности реализации
### Аутентификация и сессии
- JWT подписывается `JWT_SECRET`, хранится в HttpOnly cookie `access_token`,
  `SameSite=Strict`, флаг `Secure` включён в production.
- Пароли хранятся только как bcrypt-хеши (cost 12).
- Выход очищает cookie.

### Изоляция пользователей
- Все запросы к `people`, `events`, `positions` фильтруются по `user_id` из JWT;
  чужой ресурс возвращает `404`.
- Первый созданный человек автоматически становится `root_person_id` пользователя.

### Дерево и валидация
- Проверка дат: год смерти не раньше года рождения; родители не могут совпадать и быть
  потомками человека (обход циклов).
- Удаление человека запрещено, если у него есть дети или он является корнем дерева.
- Позиции сохраняются в `person_positions` (upsert), сброс — массовое удаление по пользователю.

### Фото людей
- Принимаются JPEG/PNG/WebP (определение по MIME по сигнатуре), до `uploads.max_size_mb` МБ.
- Изображение ресайзится до `uploads.max_dimension` (по умолчанию 1000 px), пережимается в JPEG.
- Файлы хранятся в `UPLOADS_BASE_DIR/photos/<user_id>/<person_id>.jpg`, публичный путь —
  `/uploads/photos/...`, раздаётся backend, а в production проксируется через nginx.

### Логирование и graceful shutdown
- Уровни `DEBUG`/`INFO`/`WARN`/`ERROR`; `LOGGER_OUTPUT` — `stdout`, `file` или `both`,
  для файла используется ротация по размеру.
- При `SIGINT`/`SIGTERM` сервер перестаёт принимать соединения, ждёт активные запросы
  (таймаут 10 с) и закрывает пул БД.
- Каждый запрос получает `X-Request-ID` (берётся из заголовка или генерируется) и пишется в лог.

### Миграции
- Применяются автоматически при старте (`goose.UpContext`), файлы встроены в бинарник.
- Текущие миграции: пользователи, люди, корень пользователя, события жизни, позиции.
