# Инструкция по релизу

Документ описывает, как выпустить новую версию MyTreeResearch: от проверок до публикации
образов в GHCR, GitHub Release и обновления production.

## Схема версионирования
- Формат тега: **`vX.Y.Z`** (Semantic Versioning), допускаются предрелизы `vX.Y.Z-rc.1`.
- Поля:
  - `Y` (minor) — новая функциональность без обратной несовместимости;
  - `X` (major) — ломающие изменения API/поведения;
  - `Z` (patch) — исправления и мелкие улучшения.
- Пример: `v0.1.0`, `v0.2.0`, `v0.2.1`, `v0.2.1-rc.1`.
- Теги, не соответствующие `vX.Y.Z`, workflow `release.yml` отклонит.

## Что публикуется
- Docker-образы в GitHub Container Registry:
  - `ghcr.io/<owner>/my-tree-research-backend`
  - `ghcr.io/<owner>/my-tree-research-frontend`
- Теги образов: `X.Y.Z`, `X.Y`, `sha-<short>` и `latest`.
- GitHub Release с автоматически сгенерированными release notes и текстом из `Changelog.md`.

## Подготовка релиза

### 1. Код и документация
- Убедитесь, что рабочая ветка `master`, и нет незакоммиченных изменений:
  ```bash
  git checkout master
  git pull --ff-only
  git status
  ```
- Обновите `Changelog.md`:
  - перенесите пункты из `## [Unreleased]` в новую секцию `## [X.Y.Z] - YYYY-MM-DD`;
  - создайте новый пустой `## [Unreleased]`.
- Если менялись переменные окружения, `config.yaml`, эндпоинты или инфраструктура — обновите
  `Readme.md` и `.env.example`.
- Если менялись API-аннотации в Go-коде — перегенерируйте Swagger (`make swag`).

### 2. Локальная проверка
Запустите проверки перед релизом:
```bash
# backend
gofmt -l $(find . -name '*.go' -not -path './docs/*')   # должен быть пустым
go vet ./...
go test ./... -race
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/server ./cmd/main.go

# frontend
cd front
npm ci
npm run build
```
Коммит и пуш:
```bash
git add .
git commit -m "chore(release): v0.2.0"
git push origin master
```
Убедитесь, что все проверки прошли без ошибок.

## Создание релиза

### 1. Тег
```bash
git tag -a v0.2.0 -m "Release v0.2.0"
git push origin v0.2.0
```

### 2. Что произойдёт автоматически
Push тега запускает `.github/workflows/release.yml`:
1. **Test** — проверка формата тега, `go test ./... -race`, `npm ci && npm run build`.
2. **Publish** — сборка и пуш двух образов в GHCR (публикация привязана к GitHub
   Environment `production`; если включены protection rules — подтвердите деплой в интерфейсе
   GitHub: Settings → Environments → production).
3. **GitHub Release** — создаётся релиз с notes из `Changelog.md` и автоматическим списком
   изменений; предрелизные теги помечаются как pre-release.

Результаты видны в Actions → Release, ссылки на образы — в Summary джоба `publish`.

### 3. Ручной запуск (без нового тега)
Если тег уже создан, а workflow упал на публикации:
- Actions → **Release** → **Run workflow** → укажите `tag` (например `v0.2.0`).
Workflow переиспользует существующий тег и повторит шаги.

## Проверка после публикации
- В GitHub: Packages → `my-tree-research-backend`, `my-tree-research-frontend` —
  появились версии с тегом `0.2.0` и `latest`.
- В GitHub: Releases — опубликован `v0.2.0` с заметками.
- Убедитесь, что образы запускаются на staging/prod (см. следующий раздел).

## Деплой на production
На сервере:
```bash
cd /opt/my-tree-research
git pull --ff-only                      # обновить docker-compose.prod.yml и файлы, если менялись

# в .env выставить нужный тег (или выполнить экспорт переменной)
sed -i 's/^IMAGE_TAG=.*/IMAGE_TAG=v0.2.0/' .env

docker compose --env-file .env -f docker-compose.prod.yml pull
docker compose --env-file .env -f docker-compose.prod.yml up -d
docker image prune -f
```
Проверки:
```bash
docker compose --env-file .env -f docker-compose.prod.yml ps
curl -f http://localhost/health          # {"status":"ok"}
curl -f http://localhost/healthz         # ok
```
Для доступа к приватным GHCR-пакетам на сервере должен быть выполнен
`docker login ghcr.io -u <github-username> --password-stdin` с токеном правом `read:packages`.

### Откат
```bash
sed -i 's/^IMAGE_TAG=.*/IMAGE_TAG=v0.1.0/' .env
docker compose --env-file .env -f docker-compose.prod.yml pull
docker compose --env-file .env -f docker-compose.prod.yml up -d
```
Автоматического отката миграций нет: если релиз содержит новые миграции, перед обновлением
сделайте бэкап БД (`pg_dump`) и при логической несовместимости откатывайтесь на согласованный
дамп вместе с предыдущим образом.

## Чек-лист релиза
- [ ] `master` синхронизирован с `origin`, локальные проверки пройдены.
- [ ] `Changelog.md`: секция `[X.Y.Z]` с датой, секция `[Unreleased]` пустая.
- [ ] `Readme.md` и `.env.example` соответствуют изменениям.
- [ ] Требуемые секреты/переменные окружения на сервере актуальны.
- [ ] Бэкап БД и тома `uploads` перед обновлением с миграциями.
- [ ] Тег `vX.Y.Z` запушен, workflow `Release` успешен.
- [ ] GitHub Release опубликован, образы с тегом доступны в GHCR.
- [ ] Production обновлён до `IMAGE_TAG=vX.Y.Z`, `/health` и `/healthz` отвечают `200`.

## Troubleshooting
| Симптом | Причина и решение |
|---|---|
| `Invalid release tag` в workflow | Тег не вида `vX.Y.Z`. Создайте корректный тег или запустите workflow вручную с корректным `tag`. |
| `denied: permission_denied` при push в GHCR | В Settings → Actions → General → Workflow permissions недостаточно прав, либо пакет уже принадлежит другому репозиторию. Нужно `packages: write` (уже задано в workflow) и доступ актора к пакету. |
| `docker compose pull` — `unauthorized` | Приватный пакет GHCR. Выполните `docker login ghcr.io` с токеном `read:packages` или сделайте пакет публичным. |
| `POSTGRES_PASSWORD is required` / `JWT_SECRET is required` | В `.env` не заданы обязательные секреты. Заполните все переменные со знаком `:?` в `docker-compose.prod.yml`. |
| `curl /health` возвращает 503 | Backend не может пингануть PostgreSQL: проверьте `postgres` (`healthy`), совпадение `DB_USER`/`DB_NAME`/`DB_PASSWORD` и логи `docker compose ... logs backend`. |
| Страница входа не работает по HTTPS / cookie не сохраняются | В production cookie имеет флаг `Secure`; сайт должен открываться по HTTPS, а `CORS_ALLOWED_ORIGINS` должен точно совпадать с origin. |
| Фронтенд отдаёт 502 на `/api` или `/health` | nginx не резолвит backend. Проверьте, что сервис `backend` healthy и переменная `BACKEND_UPSTREAM` указывает на `http://backend:8080`. В конфиге использован динамический resolver Docker DNS (`127.0.0.11`). |
