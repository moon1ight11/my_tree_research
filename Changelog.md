# Changelog

## [Unreleased]

## [1.0.0] - 2026-12-22

### Добавлено
- `GET /health` — проверка доступности сервера и PostgreSQL (`200 {"status":"ok"}` / `503`).
- Контейнеризация: `Dockerfile` для backend (multi-stage, non-root пользователь) и
  `front/Dockerfile` + `front/nginx.conf.template` для SPA и reverse-proxy.
- `docker-compose.yml` (dev: postgres + backend + frontend) и `docker-compose.prod.yml`
  (образы из GHCR, healthcheck, volume для загрузок и логов).
- CI/CD в GitHub Actions: `ci.yml` (lint/test/build + сборка образов), `release.yml`
  (публикация образов в GHCR и GitHub Release по тегу `vX.Y.Z`), `docker-cleanup.yml`.
- Dependabot для Go, npm, Docker и GitHub Actions.
- Документация: `Readme.md`, `Changelog.md`, `Release.md`.

### Изменено
- `docker-compose.yml` теперь поднимает полный стек; для локальной разработки только с БД
  используйте `docker compose up -d postgres`.
- `.env.example` приведён в соответствие с реальными переменными приложения и дополнен
  production-шаблоном.

### Безопасность
- В production Swagger UI отключён.
- В `docker-compose.prod.yml` обязательные секреты (`JWT_SECRET`, `DB_PASSWORD`,
  `POSTGRES_PASSWORD`) не имеют значений по умолчанию.

## [0.1.0] - TBD

Первый публичный релиз: базовое приложение для ведения генеалогического дерева.
Дата проставляется при выпуске (см. `Release.md`).

### Добавлено
- **Backend (Go 1.25, Gin)**:
  - регистрация/вход по email и паролю, JWT в HttpOnly cookie, bcrypt;
  - CRUD людей с валидацией родственных связей и защитой от циклов;
  - события жизни (`life_events`) с годом и порядком;
  - загрузка/удаление фото людей (JPEG/PNG/WebP, ресайз и пережатие);
  - сохранение и сброс ручных позиций узлов дерева;
  - статистика по дереву и таймлайн;
  - авто-миграции PostgreSQL через `goose`;
  - структурированное логирование (`log/slog`), `X-Request-ID`, graceful shutdown.
- **Frontend (React 18, esbuild)**:
  - экраны входа/регистрации и страница дерева;
  - граф на `@xyflow/react` с автоматической раскладкой `@dagrejs/dagre`;
  - карточка человека, редактирование, создание родственников;
  - панели статистики и таймлайна, фильтр по ветке, экспорт дерева;
  - адаптивная вёрстка, PWA (manifest + service worker).
- **Инфраструктура**:
  - OpenAPI-спецификация `docs/swagger.yaml` / `docs/swagger.json`;
  - конфигурация `config.yaml` + переменные окружения.
