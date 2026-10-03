# Техническое задание: mytreeresearch

## 1. Общее описание

mytreeresearch — веб-приложение для ведения личного генеалогического
дерева. Пользователь создаёт своё дерево родственников, добавляет
людей, события жизни, фотографии, смотрит статистику по дереву.

Название: mytreeresearch
Репозиторий: mytreeresearch
Язык интерфейса: русский
Язык объяснений наставника-ИИ (если применимо): русский
Стиль: «старая бумага», чертёжный шрифт

### 1.1. Ключевые сценарии

- Регистрация и вход по email + password
- Просмотр своего дерева в виде интерактивного графа
  (ReactFlow): зум, панорамирование
- Клик на человека → модалка с полной информацией
- Добавление, редактирование, удаление людей
- Добавление событий жизни (год + описание)
- Загрузка фото человека
- Переключение режимов отображения: всё дерево / папина ветка /
  мамина ветка
- Поиск по имени/фамилии с подсветкой и центрированием
- Статистика по дереву (выдвижная панель)

### 1.2. Принципы

- Один пользователь — одно дерево. Данные изолированы по user_id.
- Строгие горизонтальные уровни поколений.
- Данные грузятся один раз (`GET /api/v1/private/people`),
  фильтрация веток и раскладка — на фронте.
- Все фото конвертируются в JPEG при загрузке.
- JWT в HttpOnly cookie, SameSite=Strict.
- Никакого seed демо-данных — пользователь наполняет дерево сам.

---

## 2. Архитектура

### 2.1. Компоненты

Nginx (единая точка входа, порт 80):
- /            → frontend (SPA, статика)
- /api/v1/*    → backend (порт 8080)
- /uploads/*   → backend (статика фото, public)

Backend (Go):
- HTTP API на Gin
- Usecases (бизнес-логика)
- Repositories (database/sql + pgx)
- JWT в HttpOnly cookie
- Загрузка и конвертация фото в JPEG
- Раздача /uploads

PostgreSQL 15 — единственная БД, том pgdata.

Frontend (React):
- SPA на Vite
- CSS Modules
- JSX (без TypeScript)
- ReactFlow для графа
- react-query для серверного стейта
- react-hook-form + zod для форм

### 2.2. Структура репозитория

mytreeresearch/
├── backend/
│   ├── cmd/server/main.go
│   ├── pkg/logger/           — кастомный логгер на slog
│   ├── internal/
│   │   ├── config/           — config.yaml + ENV
│   │   ├── app/              — инициализация зависимостей
│   │   ├── domain/           — основные типы
│   │   ├── delivery/
│   │   │   ├── router/       — Gin-роутер
│   │   │   ├── handlers/     — хендлеры по сущностям
│   │   │   ├── jwt/          — пакет JWT
│   │   │   └── middleware/   — auth, CORS, logger
│   │   ├── usecases/         — бизнес-логика
│   │   └── repository/       — работа с БД
│   ├── migrations/           — goose
│   ├── uploads/photos/{user_id}/{person_id}.jpg
│   ├── config.yaml
│   ├── go.mod, go.sum, Dockerfile
├── frontend/
│   ├── src/
│   │   ├── api/              — функции запросов
│   │   ├── components/
│   │   │   ├── TreeView/
│   │   │   ├── PersonCard/
│   │   │   ├── PersonModal/
│   │   │   ├── StatisticsPanel/
│   │   │   ├── SearchBar/
│   │   │   └── AuthForm/
│   │   ├── pages/
│   │   │   ├── AuthPage/
│   │   │   └── TreePage/
│   │   ├── hooks/
│   │   ├── utils/
│   │   ├── styles/
│   │   ├── App.jsx, main.jsx
│   ├── public/
│   ├── index.html, vite.config.js, Dockerfile
├── nginx/nginx.conf
├── docker-compose.yml
├── .env.example
├── .github/workflows/ci.yml
├── TZ.md
├── ROADMAP.md
└── README.md

### 2.3. Технологический стек

Backend:
- Go 1.22+
- Gin (github.com/gin-gonic/gin)
- database/sql + pgx (jackc/pgx/v5/stdlib)
- goose (pressly/goose)
- golang-jwt/jwt/v5
- bcrypt
- log/slog + кастомная обёртка
- config.yaml (gopkg.in/yaml.v3) + ENV
- disintegration/imaging — конвертация фото в JPEG
- testify, testcontainers-go — тесты
- golangci-lint

Frontend:
- React 18
- Vite 5
- JSX (без TypeScript)
- CSS Modules
- React Router v6
- ReactFlow (reactflow или @xyflow/react)
- @tanstack/react-query
- react-hook-form + zod
- Шрифт PT Mono (Google Fonts, OFL) — чертёжный аналог ГОСТ

Инфраструктура:
- Docker + Docker Compose
- Nginx
- GitHub Actions (CI: lint + test backend)

### 2.4. Конфигурация

config.yaml (основная конфигурация):
- server.port — порт HTTP (default 8080)
- server.mode — development | production
- database.host, database.port, database.name, database.user
- database.sslmode
- jwt.ttl_hours — время жизни токена (default 8)
- jwt.cookie_name — имя cookie (default access_token)
- uploads.base_dir — папка для фото (default ./uploads)
- uploads.max_size_mb — максимум размера (default 5)
- uploads.max_dimension — ресайз (default 1000)
- cors.allowed_origins — список origin
- logger.level — DEBUG | INFO | WARN | ERROR
- logger.output — stdout | file | both
- logger.file_path — путь к файлу логов

ENV (секреты, переопределяют config.yaml):
- DB_PASSWORD
- JWT_SECRET

ENV (опционально, переопределяют config.yaml):
- CONFIG_PATH — путь к config.yaml (default ./config.yaml)
- SERVER_PORT, DATABASE_HOST, ... — все поля конфига можно
  переопределить

---

## 3. Модель данных (PostgreSQL)

### 3.1. Общие правила

- Все ID — SERIAL PRIMARY KEY
- created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
- updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW() с триггером
- Soft delete не используется, каскады — на уровне FK
- Enum-значения — CHECK constraint
- Триггер set_updated_at() на plpgsql

### 3.2. Таблица users

- id — SERIAL PRIMARY KEY
- email — VARCHAR(255) UNIQUE NOT NULL
- password_hash — VARCHAR(255) NOT NULL
- created_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()

### 3.3. Таблица people

- id — SERIAL PRIMARY KEY
- user_id — INT NOT NULL REFERENCES users(id) ON DELETE CASCADE
- first_name — VARCHAR(100) NOT NULL
- last_name — VARCHAR(100) NOT NULL
- middle_name — VARCHAR(100) NULL
- maiden_name — VARCHAR(100) NULL (девичья фамилия, для женщин)
- gender — VARCHAR(10) NOT NULL DEFAULT 'unknown'
  CHECK (gender IN ('male','female','unknown'))
- birth_year — INT NULL
- birth_place — TEXT NULL
- death_year — INT NULL
- death_cause — TEXT NULL
- death_place — TEXT NULL
- burial_place — TEXT NULL
- occupation — TEXT NULL
- spouse_info — TEXT NULL
- is_alive — VARCHAR(10) NOT NULL DEFAULT 'unknown'
  CHECK (is_alive IN ('alive','dead','unknown'))
- photo_path — VARCHAR(255) NULL
- search_info — TEXT NULL
- father_id — INT NULL REFERENCES people(id) ON DELETE SET NULL
- mother_id — INT NULL REFERENCES people(id) ON DELETE SET NULL
- created_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()
- updated_at — TIMESTAMPTZ NOT NULL DEFAULT NOW()

Триггер: people_updated_at BEFORE UPDATE.
Индексы: idx_people_user_id, idx_people_father_id,
idx_people_mother_id, idx_people_last_name, idx_people_first_name.

Примечания:
- last_name — актуальная фамилия
- maiden_name — девичья (для женщин)
- spouse_info — свободный текст о супруге (не структурная связь)
- father_id и mother_id — родители, оба опциональны

### 3.4. Таблица life_events

- id — SERIAL PRIMARY KEY
- person_id — INT NOT NULL REFERENCES people(id) ON DELETE CASCADE
- year — INT NOT NULL
- description — TEXT NOT NULL
- order_number — INT NOT NULL DEFAULT 0

Индексы: idx_life_events_person_id, idx_life_events_order.

### 3.5. Диаграмма связей

users 1 — ∞ people
people 1 — ∞ people (father_id)
people 1 — ∞ people (mother_id)
people 1 — ∞ life_events

### 3.6. Миграции (goose)

- migrations/0001_users.sql — users, триггер set_updated_at
- migrations/0002_people.sql — people, индексы, триггер
- migrations/0003_life_events.sql — life_events, индексы

Формат goose: -- +goose Up / -- +goose Down.

---

## 4. API-контракт

### 4.0. Общие правила

Базовый префикс: /api/v1

Формат: JSON, Content-Type: application/json; charset=utf-8

Аутентификация: HttpOnly cookie access_token (JWT HS256).
SameSite=Strict, Path=/, Secure в prod.
CSRF-защита не используется — SameSite=Strict достаточно.

Коды ответов:
- 200 — успех
- 201 — создано
- 204 — успех без тела
- 400 — ошибка валидации
- 401 — не авторизован
- 403 — нет прав (чужая сущность)
- 404 — не найдено
- 409 — конфликт (email занят, есть дети при удалении)
- 413 — файл слишком большой
- 500 — внутренняя ошибка

Формат ошибки:
{
  "error": "сообщение"
}
(без code/details — в исходном ТЗ так, оставляем простым)

Публичные роуты — префикс /api/v1/public/*.
Приватные — /api/v1/private/*.

ID — int (serial).

### 4.1. Аутентификация (публичные)

POST /api/v1/public/auth/register
Тело: { email, password }
Валидация: email формат, password минимум 8 символов.
Действие: создать user, хэшировать пароль bcrypt cost 12,
сгенерировать JWT, поставить cookie.
Ответ 201: { access_token: "..." }
409 если email занят.

POST /api/v1/public/auth/login
Тело: { email, password }
Ответ 200: { access_token: "..." }
401 если неверные данные.

Cookie access_token: HttpOnly, SameSite=Strict, Path=/,
Max-Age = jwt.ttl_hours * 3600, Secure в prod.

### 4.2. Аутентификация (приватные)

POST /api/v1/private/auth/logout
Ответ 204, cookie очищается (Max-Age=0).

### 4.3. Люди

GET /api/v1/private/people
Возвращает всех людей текущего пользователя (основные поля,
без событий).
Ответ 200: массив объектов Person (без life_events).

Поля Person в ответе:
- id, user_id, first_name, last_name, middle_name, maiden_name,
  gender, birth_year, birth_place, death_year, death_cause,
  death_place, burial_place, occupation, spouse_info, is_alive,
  photo_path, search_info, father_id, mother_id, created_at,
  updated_at, age (вычисляется на бэке, см. §5.4)

GET /api/v1/private/people/{id}
Возвращает одного человека + его события жизни.
Ответ 200: Person + поле life_events: [{id, year, description,
order_number}].
404 если не найден или принадлежит другому пользователю.

POST /api/v1/private/people
Тело: все поля Person, кроме id, user_id, photo_path,
created_at, updated_at, age.
Обязательные: first_name, last_name.
father_id / mother_id — если указаны, должны принадлежать тому же
пользователю, иначе 400.
Ответ 201: созданный Person.

PUT /api/v1/private/people/{id}
Тело: поля для обновления (частичное обновление).
Валидация та же.
Ответ 200: обновлённый Person.

DELETE /api/v1/private/people/{id}
Проверка: если на этого человека ссылаются father_id или
mother_id других людей — 409 с сообщением «Нельзя удалить:
есть дети».
Иначе — удаление, файл фото тоже удаляется.
При удалении связанных father_id / mother_id у других людей
срабатывает ON DELETE SET NULL.
Ответ 204.

### 4.4. События жизни

POST /api/v1/private/people/{id}/events
Тело: { year, description, order_number? }
Проверка: person принадлежит пользователю.
Ответ 201: созданное событие.

PUT /api/v1/private/events/{id}
Тело: { year?, description?, order_number? }
Проверка: событие принадлежит человеку пользователя.
Ответ 200.

DELETE /api/v1/private/events/{id}
Ответ 204.

### 4.5. Фото

POST /api/v1/private/people/{id}/photo
multipart/form-data, поле file.
Проверка:
- размер ≤ uploads.max_size_mb
- MIME через магические байты (http.DetectContentType):
  image/jpeg, image/png, image/webp
- если не изображение — 400
Действие:
- декодировать, ресайз до uploads.max_dimension по большей стороне
  (если больше), конвертация в JPEG quality 85
- сохранить в uploads/photos/{user_id}/{person_id}.jpg
- обновить people.photo_path = /uploads/photos/{user_id}/{person_id}.jpg
- если было старое фото — перезаписать
Ответ 200: { photo_path: "..." }
413 если файл больше лимита.
400 если не изображение.

DELETE /api/v1/private/people/{id}/photo
Удаляет файл и обнуляет photo_path.
Ответ 204.

### 4.6. Статистика

GET /api/v1/private/statistics
Возвращает объект статистики (см. §5.5).
Ответ 200.

### 4.7. Служебные

GET /health — публичный.
200: { status: "ok", db: "ok" }.

GET /uploads/* — публичная раздача фото.
Gin static handler, отдаёт файлы из uploads/. Без auth
(имена файлов содержат user_id и person_id, но перебор
не защищён — приемлемо для пет-проекта).

## 5. Бизнес-логика

### 5.1. Изоляция данных

Все приватные ручки:
1. Читают JWT из cookie
2. Извлекают user_id
3. Работают только с данными этого user_id

Проверка принадлежности:
- Для Person: SELECT ... WHERE id = $1 AND user_id = $2
- Если не найдено — 404 (не 403, чтобы не палить существование)
- Для LifeEvent: JOIN people ON life_events.person_id = people.id
  WHERE life_events.id = $1 AND people.user_id = $2

Все запросы к БД — параметризованные, никакого fmt.Sprintf.

### 5.2. Валидация

Валидация — вручную в хендлерах (как в исходном ТЗ).

Правила для Person:
- first_name: не пустое, 1–100 символов
- last_name: не пустое, 1–100 символов
- middle_name, maiden_name: до 100, опционально
- gender: одно из male, female, unknown
- birth_year, death_year: 4-значное число, 1000 ≤ год ≤ текущий+1
- is_alive: одно из alive, dead, unknown
- father_id, mother_id: если указаны — существуют и принадлежат
  тому же пользователю, не совпадают с id самого человека
- Прочие текстовые поля — до 5000 символов

Правила для LifeEvent:
- year: 4-значное число, 1000 ≤ год ≤ текущий+1
- description: не пустое, до 1000 символов
- order_number: ≥ 0

Правила для User:
- email: формат RFC 5322 (упрощённый regex), до 255
- password: минимум 8 символов

Ошибки валидации → 400 с человекочитаемым сообщением.

### 5.3. Возраст (age)

Вычисляется на бэке при отдаче Person. Не хранится в БД.

Логика:
- Если birth_year = NULL → age = NULL
- Если is_alive = 'unknown' → age = NULL (не считаем)
- Если is_alive = 'alive' → age = текущий год − birth_year
- Если is_alive = 'dead' и death_year != NULL →
  age = death_year − birth_year
- Если is_alive = 'dead' и death_year = NULL → age = NULL

Текущий год берётся из time.Now().Year().

### 5.4. Средняя продолжительность жизни

Для статистики. Считается по людям, у которых есть
и birth_year, и death_year (независимо от is_alive — если
оба года известны, человек учтён).

Средние:
- Общая: AVG(death_year − birth_year) по всем подходящим
- По мужчинам: WHERE gender = 'male'
- По женщинам: WHERE gender = 'female'

Округление до 1 знака после запятой. Если нет данных — null.

### 5.5. Статистика (структура ответа)

GET /api/v1/private/statistics возвращает:

{
  total_people: int,
  alive: int,
  dead: int,
  status_unknown: int,
  male: int,
  female: int,
  gender_unknown: int,
  avg_lifespan: float | null,
  avg_lifespan_male: float | null,
  avg_lifespan_female: float | null,
  siblings: int,
  nephews: int,
  uncles_aunts: int,
  cousins: int,
  children: int,
  grandchildren: int,
  generations_count: int,
  people_by_generation: [{ generation: int, count: int }],
  fathers_branch: {
    total: int,
    avg_lifespan_male: float | null,
    avg_lifespan_female: float | null
  },
  mothers_branch: {
    total: int,
    avg_lifespan_male: float | null,
    avg_lifespan_female: float | null
  }
}

### 5.6. Расчёт родственных категорий

Требует определения «корня» дерева. Корень — владелец дерева.
Но в БД нет флага «это я». Возможные варианты:
- A. Добавить в users поле root_person_id
- B. Определять корень автоматически: человек, у которого нет
  ни отца, ни матери в дереве, и который является «центральным»
- C. Считать корнем человека с минимальным id среди тех,
  у кого нет родителей

В исходном ТЗ корень не определён явно. Принимаем вариант A:
в users добавить root_person_id INT NULL REFERENCES people(id)
ON DELETE SET NULL. При первом создании человека, если
root_person_id = NULL, он становится корнем. Пользователь может
сменить корень (в backlog, не в MVP).

Если root_person_id = NULL и есть люди — корень не определён,
все родственные категории = 0 или null, статистика всё равно
возвращается.

Определения (относительно корня R):

**Уровни (generations):**
- generation(R) = 0
- generation(отец) = generation(мать) = generation(R) − 1
- generation(ребёнок) = generation(родитель) + 1
- Для остальных — через BFS от R по связям родитель-ребёнок
  (и вверх, и вниз)

**siblings (братья/сёстры):**
Все люди с generation = 0, кроме самого R.
(Включая двоюродных, троюродных и т.д. — по исходному ТЗ
«все на том же генеалогическом уровне».)

**uncles_aunts (дяди/тёти):**
Все люди с generation = −1, кроме отца и матери R.

**cousins (двоюродные братья/сёстры):**
Все люди с generation = 0, кроме R и кроме siblings.
(То есть дети дядь/тёть. В исходном ТЗ отдельно cousins не
выделены — они попадают в siblings. Но раз в API есть cousins,
разделим: siblings = дети тех же родителей, cousins = остальные
на уровне 0.)

Уточнение: siblings = дети отца или матери R (те же родители,
что у R, или один из них). cousins = все остальные на уровне 0.

**nephews (племянники/племянницы):**
Все люди с generation = +1, у которых родитель — siblings R
(кровный брат/сестра), не R сам.

**children (дети):**
Все люди с generation = +1, у которых father_id = R.id
или mother_id = R.id.

**grandchildren (внуки):**
Все люди с generation = +2, у которых родитель — ребёнок R.

**generations_count (глубина дерева):**
max(generation) − min(generation) + 1.

**people_by_generation:**
GROUP BY generation, отсортировано по generation.

### 5.7. Ветки отца и матери

**Папина ветка** (fathers_branch):
- Множество людей, достижимых от отца R по связям
  родитель-ребёнок в обе стороны (вверх — предки отца,
  вниз — потомки отца), исключая мать R и её предков/потомков
  (кроме общих детей R и M — они включены).
- Если у R нет отца в дереве — ветка пустая.

Формально:
1. Начать с F = отец R.
2. BFS по связям father_id/mother_id (вверх) и по обратным
   связям (вниз, кто считает F родителем).
3. Исключить M (мать R), всех её предков, всех её потомков,
   у которых нет общего родителя с R.
4. Дети R (общие с M) — включены в обе ветки.

**Мамина ветка** — аналогично с M.

**Статистика по веткам:**
- total — количество людей в ветке
- avg_lifespan_male — средняя продолжительность жизни мужчин
  в ветке
- avg_lifespan_female — средняя продолжительность жизни женщин
  в ветке

### 5.8. Удаление человека

При DELETE /people/{id}:
1. Проверить принадлежность user_id
2. Проверить, есть ли люди с father_id = id или mother_id = id
   - Если есть → 409 с сообщением
3. Удалить файл фото (если есть)
4. Удалить запись (каскадно удалятся life_events)

У людей, у которых этот человек был отцом или матерью,
поля обнулятся автоматически (ON DELETE SET NULL) — но это
недостижимо из-за проверки на шаге 2. Проверка нужна, чтобы
дать пользователю внятную ошибку вместо тихого обнуления.

### 5.9. Создание человека с родителями

При POST /people с указанными father_id / mother_id:
1. Проверить, что оба существуют и принадлежат пользователю
2. Проверить, что отец — male (или unknown), мать — female
   (или unknown). Если отец указан female — 400. Аналогично мать.
3. Проверить, что id человека не совпадает с отцом/матерью
4. Проверить, что father_id ≠ mother_id

При PUT — те же проверки.

Циклы (человек — свой предок) не проверяем в MVP — редкий кейс,
пользователь сам не создаст. В backlog — проверка через BFS.

### 5.10. Загрузка фото

Алгоритм:
1. Проверить размер (≤ uploads.max_size_mb) через
   http.MaxBytesReader
2. Прочитать первые 512 байт → http.DetectContentType
3. Разрешены: image/jpeg, image/png, image/webp. Иначе 400.
4. Декодировать через image.Decode (с импортом нужных
   декодеров)
5. Если ширина или высота > max_dimension — ресайз
   с сохранением пропорций (imaging.Fit или imaging.Resize)
6. Конвертация в JPEG quality 85
7. Создать папку uploads/photos/{user_id}/, если нет
8. Сохранить как {person_id}.jpg (перезаписать, если есть)
9. Обновить people.photo_path = /uploads/photos/{user_id}/{person_id}.jpg

Старое фото перезаписывается автоматически (то же имя файла).
Никаких отдельных удалений не нужно.

### 5.11. Аутентификация

JWT:
- Алгоритм HS256
- Payload: sub (user_id), iat, exp
- TTL — jwt.ttl_hours (default 8)
- Секрет — ENV JWT_SECRET (минимум 32 символа)

Cookie:
- Имя: jwt.cookie_name (default access_token)
- HttpOnly: true
- SameSite: Strict
- Path: /
- Max-Age: jwt.ttl_hours * 3600
- Secure: только если server.mode = production

Refresh-токен не используется. По истечении — 401, фронт
редиректит на /auth.

Middleware auth:
- Читает cookie
- Парсит и валидирует JWT
- При ошибке → 401
- Кладёт user_id в контекст Gin

### 5.12. CORS

Настраивается через config.yaml (cors.allowed_origins — список).

Middleware CORS:
- Разрешает origin из списка
- Access-Control-Allow-Credentials: true (для cookie)
- Методы: GET, POST, PUT, DELETE, OPTIONS
- Заголовки: Content-Type, Accept
- OPTIONS → 204

В production фронт и бэк на одном origin (через Nginx),
CORS не срабатывает, но middleware остаётся для dev.

---

## 6. Логирование

### 6.1. Формат

Кастомный логгер на базе log/slog в pkg/logger.

Формат строки:
[2024-01-01T12:00:00Z] [LEVEL] [component] message key=value key=value

Уровни: DEBUG, INFO, WARN, ERROR.
Уровень — logger.level из config.yaml.

Вывод:
- По logger.output: stdout | file | both
- Файл — logger.file_path (default ./logs/app.log)
- Ротация: при 100 МБ переименовать в app.log.1 (старый удаляется).
  Своя реализация, без внешних зависимостей.

### 6.2. Что логируем

HTTP-запросы (middleware, после ответа):
- request_id (UUID), method, path, status, duration_ms,
  user_id (если есть), ip
INFO для 2xx/3xx, WARN для 4xx, ERROR для 5xx.

Аутентификация:
- INFO: успешная регистрация (user_id), вход (user_id)
- WARN: неудачный вход (email без user_id)
- INFO: выход

Люди:
- INFO: создание (user_id, person_id)
- INFO: обновление (user_id, person_id)
- INFO: удаление (user_id, person_id)
- WARN: попытка удалить с детьми → 409

События:
- INFO: создание/обновление/удаление (user_id, person_id, event_id)

Фото:
- INFO: загрузка (user_id, person_id, size_bytes, format)
- WARN: отклонено (user_id, reason)

Статистика:
- INFO: запрос (user_id, duration_ms, people_count)

Ошибки:
- ERROR: 500-е со стектрейсом
- ERROR: ошибки БД без PII

### 6.3. Чего НЕ логируем

- Пароли
- JWT-токены целиком
- Содержимое cookie
- Полные тела запросов
- Содержимое фото

### 6.4. Интерфейс

pkg/logger:
- Debug(msg, kv...)
- Info(msg, kv...)
- Warn(msg, kv...)
- Error(msg, kv...)
- With(kv...) Logger — дочерний с полями

---

## 7. Обработка ошибок

### 7.1. Формат ответа

В исходном ТЗ — простой формат:
{
  "error": "сообщение"
}

Оставляем так. Никаких code/details.

### 7.2. Обработка в хендлерах

Хендлеры возвращают c.JSON(status, gin.H{"error": msg}).

Для внутренних ошибок (500):
- Логировать детали через logger.Error
- Отдавать общее сообщение «internal error» (без деталей)

### 7.3. Ошибки БД

- sql.ErrNoRows → 404
- UNIQUE violation (email) → 409
- FK violation → 400 (например, father_id не существует)
- CHECK violation → 400
- Остальное → 500

Разбор через pgconn.PgError (pgx stdlib возвращает его).

### 7.4. Типичные коды

- 400: невалидные данные, неверный формат фото, father_id
  не существует
- 401: нет cookie, невалидный JWT, истёк
- 403: не используется (используем 404 для чужого)
- 404: не найдено или чужое
- 409: email занят, есть дети при удалении
- 413: файл больше лимита
- 500: ошибка БД, ошибка декодирования фото, паника

---

## 8. Конвенции кода

### 8.1. Backend

Слои:
- handlers → usecases → repository → db

Правила:
- Handlers тонкие: парсят, вызывают usecase, отвечают
- Usecases — вся бизнес-логика, не знают о Gin
- Repository — только SQL, возвращает доменные типы
- Domain — структуры без методов (кроме простых геттеров)
- Ошибки оборачиваются через fmt.Errorf("...: %w", err)

Нейминг:
- Файлы: snake_case (person_handler.go)
- Пакеты: короткие (people, events)
- Экспортируемые — PascalCase, приватные — camelCase

Контекст:
- Все методы с БД принимают ctx context.Context
- Таймаут на уровне хендлера (30с)

Транзакции:
- Через sql.Tx, обёртка в repository.WithTx

### 8.2. Frontend

Структура:
- pages/ — страницы
- components/ — переиспользуемые и доменные
- api/ — функции fetch
- hooks/ — кастомные хуки
- utils/ — утилиты (раскладка дерева, подсчёты)
- styles/ — глобальные стили, переменные

Правила:
- Функциональные компоненты + хуки
- Один компонент — один файл (PascalCase.jsx)
- CSS Modules: Component.module.css рядом
- react-query для серверного стейта
- Локальный UI-стейт — useState/useContext

### 8.3. Git

- Ветки: main, dev, feature/*
- Conventional Commits
- PR в main через ревью, CI зелёный

### 8.4. ENV-переменные

.env.example:
- POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB, POSTGRES_PORT
- DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME
- JWT_SECRET
- CONFIG_PATH
- ENV (development | production)

## 9. Frontend

### 9.1. Общие принципы

- SPA на React 18 + Vite 5, JSX (без TypeScript)
- CSS Modules для стилей, глобальные переменные в styles/variables.css
- React Router v6 для навигации
- @tanstack/react-query для серверного стейта
- react-hook-form + zod для форм
- ReactFlow (@xyflow/react) для графа
- Авторизация через Context + react-query (проверка /auth/me
  или флаг в localStorage после логина — решаем: проверяем через
  запрос /people при старте, при 401 → /auth)
- Интерфейс на русском

### 9.2. Маршруты

Публичные:
- /auth — вход/регистрация

Приватные (redirect на /auth при 401):
- / — дерево (TreePage)
- * — 404 (простая страница)

Отдельных маршрутов для людей и статистики нет —
всё через модалки и панели на TreePage.

### 9.3. Структура папок

frontend/src/
├── api/
│   ├── client.js         — базовый fetch с credentials
│   ├── auth.js           — register, login, logout
│   ├── people.js         — CRUD, photo
│   ├── events.js         — CRUD событий
│   └── statistics.js     — getStatistics
├── components/
│   ├── TreeView/
│   │   ├── TreeView.jsx
│   │   ├── TreeView.module.css
│   │   └── layout.js     — самописная раскладка
│   ├── PersonCard/
│   │   ├── PersonCard.jsx
│   │   ├── PersonCard.module.css
│   │   └── Avatar.jsx    — фото или силуэт по полу
│   ├── PersonModal/
│   │   ├── PersonModal.jsx
│   │   ├── PersonView.jsx     — просмотр
│   │   ├── PersonForm.jsx     — редактирование/создание
│   │   ├── EventsList.jsx     — события в модалке
│   │   ├── AddParentsForm.jsx
│   │   └── AddChildForm.jsx
│   ├── StatisticsPanel/
│   │   ├── StatisticsPanel.jsx
│   │   └── StatSection.jsx
│   ├── SearchBar/
│   │   └── SearchBar.jsx
│   └── AuthForm/
│       ├── LoginForm.jsx
│       └── RegisterForm.jsx
├── pages/
│   ├── AuthPage/
│   │   ├── AuthPage.jsx
│   │   └── AuthPage.module.css
│   └── TreePage/
│       ├── TreePage.jsx
│       └── TreePage.module.css
├── hooks/
│   ├── useAuth.js
│   ├── usePeople.js      — react-query обёртки
│   ├── useTreeLayout.js  — вызывает layout.js через useMemo
│   └── useBranchFilter.js
├── utils/
│   ├── treeLayout.js     — раскладка (уровни, кластеры, координаты)
│   ├── treeFilter.js     — фильтрация по веткам
│   ├── relations.js      — подсчёты родственников для статистики
│   └── format.js         — форматирование годов, возраста
├── styles/
│   ├── variables.css
│   ├── global.css
│   └── fonts.css
├── App.jsx
└── main.jsx

### 9.4. Дизайн-система

#### 9.4.1. Палитра (CSS-переменные)

- --paper-bg: #f5f0e1 — основной фон
- --paper-card: #ede4d0 — фон карточек
- --paper-panel: #e8dcc8 — фон панелей
- --ink: #2c2418 — основной текст
- --ink-secondary: #5c4f3d — вторичный
- --ink-tertiary: #8a7d68 — третичный, placeholder
- --border: #c9bda4 — границы
- --border-strong: #a89878 — активные границы
- --accent: #8b4513 — акцент (сепия)
- --accent-hover: #6d360f — hover
- --male: #3d5a80 — силуэт мужчины
- --female: #9d4e4e — силуэт женщины
- --unknown: #8a7d68 — неизвестный пол
- --success: #5a7a3a — «жив»
- --error: #a03030 — ошибки
- --warning: #b8860b — «неизвестно»
- --shadow: rgba(44, 36, 24, 0.15)

#### 9.4.2. Шрифты

Основной: PT Mono (Google Fonts, OFL).
- Технический моноширинный, читаемый
- Подключение: <link> в index.html
- Fallback: ui-monospace, 'SF Mono', Consolas, monospace

Альтернативы (опционально, в README):
- Iosevka (OFL) — ближе к ГОСТ
- JetBrains Mono (OFL)

Если пользователь захочет аутентичный ГОСТ — в README
описание, как положить локальный TTF в public/fonts и
заменить @font-face. В MVP используем PT Mono.

#### 9.4.3. Типографика

- h1: 24px, вес 700, letter-spacing 0.5px
- h2: 20px, вес 700
- h3: 16px, вес 700
- body: 14px, line-height 1.5
- small: 12px, --ink-tertiary
- Все с letter-spacing 0.2px (чертёжный стиль)

#### 9.4.4. Отступы и скругления

- Шаг: 4px (4, 8, 12, 16, 24, 32)
- Скругления: 4px (мелкие), 8px (карточки, кнопки)
- Тени: 0 2px 8px var(--shadow), 0 4px 16px var(--shadow)

#### 9.4.5. Компоненты

- Button: primary (accent), secondary (контур), ghost, danger;
  размеры sm/md/lg; loading
- Input, Textarea, Select: подчёркнутый стиль или рамка
  в бумажном стиле
- Checkbox, Radio
- Modal: бумажный фон, тень, центрирование
- Card: фон --paper-card, рамка --border, скругление 8px
- Badge: для статусов (жив/мёртв/неизвестно)
- Spinner: чёртёжный стиль (вращающийся круг)
- EmptyState: текст + иллюстрация-заглушка
- Toast: всплывающие уведомления

#### 9.4.6. Применение палитры

- Фон приложения: --paper-bg
- Карточки на дереве: --paper-card с рамкой --border
- При hover: рамка --accent
- Модалки: --paper-panel
- Кнопка primary: фон --accent, текст --paper-bg
- Текст: --ink
- Разделители: --border

### 9.5. AuthPage

Layout:
- Центрированная карточка 400px
- Заголовок «Моё генеалогическое дерево» (PT Mono, 24px)
- Подзаголовок «Войдите или создайте аккаунт»
- Переключатель Вход/Регистрация (два таба)
- Форма под переключателем
- Ошибки под полями и общий текст ошибки

Форма входа:
- email (input)
- password (input type=password)
- Кнопка «Войти» (primary, full width)
- Ссылка «Нет аккаунта? Зарегистрироваться» — переключение таба

Форма регистрации:
- email
- password (мин 8)
- confirm_password
- Кнопка «Зарегистрироваться»
- Ссылка «Уже есть аккаунт? Войти»

Валидация через react-hook-form + zod:
- email: формат
- password: минимум 8
- confirm_password: совпадение

После успеха:
- Сохранить флаг авторизации (например, в памяти через
  react-query + invalidate)
- Редирект на /

Если уже авторизован — редирект на / при заходе на /auth
(проверка через /api/v1/private/people или отдельный флаг).

### 9.6. TreePage

Layout:
- Header (высота 56px, фон --paper-panel, рамка снизу)
  - Слева: логотип/название mytreeresearch
  - Центр: SearchBar (широкий input)
  - Справа: переключатели веток (segmented control:
    Всё / Папина / Мамина), кнопка «Статистика», кнопка
    пользователя (logout)
- Основная область: TreeView (flex: 1, position relative)
- StatisticsPanel (выдвигается справа, width 360px,
  transition 300ms)
- PersonModal (оверлей)
- Кнопка «+ Добавить человека» (fixed bottom-right, accent)

Поведение:
- При загрузке: GET /people через react-query
- Если 401 → редирект на /auth
- Данные кэшируются, инвалидация после мутаций

### 9.7. TreeView

ReactFlow в режиме read-only (без drag нод, только зум и пан).

Структура:
- ReactFlow с nodes, edges
- nodes — из useMemo(useTreeLayout(people, filter))
- edges — из useMemo(useTreeEdges(people, filter))
- Controls (кнопки зума встроены)
- Background — бумажная текстура (CSS pattern, опционально)
- MiniMap (опционально, в backlog)

Node types:
- PersonCard — кастомный компонент ноды

Поведение:
- Клик на ноду → открыть PersonModal
- Поиск → центрирование на ноде (fitView с nodes: [id])
- Смена ветки → пересчёт раскладки, плавный transition

### 9.8. PersonCard (нода)

Размер: 160×80px.

Содержимое:
- Слева: Avatar (круг 48px)
  - Если photo_path → <img src={photo_path}>
  - Иначе → SVG-силуэт, цвет по полу:
    male → --male, female → --female, unknown → --unknown
- Справа:
  - Имя (16px, bold, ellipsis)
  - Фамилия (14px, --ink-secondary, ellipsis)
  - Годы жизни: «1900–1970» или «1900–» (если жив) или
    «1900–?» (если неизвестно)
- Фон: --paper-card
- Рамка: 1px --border, при hover — --accent
- Курсор: pointer
- Тень: 0 2px 8px --shadow

Если нода в фокусе поиска — рамка 2px --accent, анимация
pulse.

### 9.9. Раскладка дерева (utils/treeLayout.js)

Вход: people (массив), filter (всё/папина/мамина),
rootPersonId (корень).

Выход: { nodes: [{id, position, data}], edges: [{id, source,
target}] }.

Алгоритм:

1. **Определить корень.**
   - Если users.root_person_id установлен — берём его.
   - Иначе — человек без родителей (father_id=null, mother_id=null).
     Если таких несколько — берём минимальный id.

2. **BFS для определения поколений.**
   - generation(root) = 0
   - От каждого человека идём вверх (к родителям) и вниз
     (к детям) с инкрементом/декрементом.
   - generation(родитель) = generation(человек) − 1
   - generation(ребёнок) = generation(человек) + 1
   - Посещаем каждого один раз. Если обнаруживается конфликт
     (два разных поколения для одного человека) — берём
     минимальное (выше в дереве).

3. **Группировка по уровням.**
   - Map<generation, Person[]>

4. **Кластеризация внутри уровня.**
   - Кластер — потомки общего предка (например, все дети
     и внуки одного деда).
   - Определяем кластеры так: на уровне 0 — дети отца
     (один кластер), дети матери (другой), сам корень.
   - Для уровней < 0: кластер = родитель, к которому ведёт
     родословная. То есть родители корня (уровень −1) — два
     кластера (отец и мать). Их братья/сёстры (тоже уровень −1)
     попадают в кластеры отца/матери соответственно (по общим
     родителям — бабушкам/дедушкам уровня −2).
   - Для уровней > 0: кластер = ребёнок уровня 0, к которому
     ведёт родословная.

5. **Сортировка кластеров.**
   - Кластеры идут слева направо по году рождения
     «корневого» человека кластера (или по id, если год
     неизвестен).
   - Отец раньше матери → его кластер левее.

6. **Сортировка внутри кластера.**
   - По году рождения (по возрастанию).
   - Если год неизвестен — в конец кластера.
   - При равенстве — по id.

7. **Раскладка координат.**
   - Ширина карточки: 180px (с отступами).
   - X: позиция = индекс в отсортированном списке уровня × 200px,
     плюс смещение кластера.
   - Y: позиция = generation × 120px.
   - Корень — X = центр всего дерева.

8. **Рёбра (edges).**
   - Для каждого человека: если father_id указан — ребро
     father → child.
   - Если mother_id указан — ребро mother → child.
   - Используем edge type «step» или «smoothstep» для
     ортогональных линий в стиле чертежа.
   - Стиль ребра: stroke --ink-secondary, 1.5px.

Кластеризация — самая сложная часть. Для MVP можно упростить:
- Считать кластерами группу людей одного уровня, объединённых
  общим родителем на уровне выше.
- Если у нескольких людей разные родители, но общие бабушки/
  дедушки — они попадают в один кластер по бабушке/дедушке.

Точный алгоритм описан в §11 исходного ТЗ. Реализация может
быть итеративной — сначала простая (все на уровне подряд,
отсортированные по году рождения), потом улучшать.

### 9.10. PersonModal

Открывается кликом на ноду или по кнопке «+ Добавить».

Два режима: view (просмотр) и edit (форма).
Третий режим — создание нового человека.

#### 9.10.1. Режим просмотра

Структура:
- Оверлей (затемнение)
- Модалка (max-width 720px, max-height 90vh, overflow-y auto,
  фон --paper-panel)
- Кнопка закрытия (крестик)
- Верхний блок:
  - Avatar крупно (96px)
  - ФИО: «Иванов Иван Иванович»
  - Девичья фамилия (если есть): «(урожд. Петрова)»
  - Годы жизни: «1900–1970 (70 лет)» / «1900–» / «1900–?»
  - Badge статуса: Жив / Умер / Неизвестно
- Секции:
  - **Рождение:** год, место
  - **Смерть:** год, причина, место, место захоронения
  - **Деятельность:** occupation
  - **Супруг(а):** spouse_info
  - **События жизни:** список «год — описание» (отсортирован
    по году, потом по order_number)
  - **Информация для поиска:** search_info (текстовый блок)
- Кнопки:
  - «Редактировать» (primary)
  - «Добавить родителей» (secondary, если не указаны оба)
  - «Добавить ребёнка» (secondary)
  - «Удалить» (danger)
  - «Закрыть»

#### 9.10.2. Режим редактирования

Форма через react-hook-form + zod.

Поля:
- first_name (обязательно)
- last_name (обязательно)
- middle_name
- maiden_name (показывать, если gender = female)
- gender (Select: male/female/unknown)
- birth_year (number)
- birth_place
- death_year (number, disabled если is_alive = alive)
- death_cause
- death_place
- burial_place
- occupation
- spouse_info (Textarea)
- is_alive (Select: alive/dead/unknown)
- search_info (Textarea)
- father_id (Select из всех людей, исключая себя и потомков)
- mother_id (Select аналогично)
- photo (file input)

События жизни — отдельный блок:
- Список: year (input number) + description (input) + кнопка удалить
- Кнопка «+ Добавить событие»
- При сохранении: diff с текущими событиями, отправка
  POST/PUT/DELETE

Кнопки: «Сохранить» (primary), «Отмена» (secondary).

При сохранении:
- PUT /people/{id} для основной информации
- Если изменились родители — тоже в PUT
- События — отдельными запросами (POST/PUT/DELETE)
- Фото — POST /people/{id}/photo
- Инвалидация react-query → перезагрузка списка

#### 9.10.3. Создание нового человека

Та же форма, но:
- Поля пустые
- father_id / mother_id могут быть предзаполнены контекстом
  (например, при «Добавить ребёнка» от родителя)
- POST /people вместо PUT

### 9.11. AddParentsForm и AddChildForm

Отдельные модалки для быстрого добавления.

**AddParentsForm:**
- Поля: имя, фамилия, отчество, год рождения, пол
- Отдельно для отца и матери
- Кнопка «Создать»

**AddChildForm:**
- Поля: имя, фамилия, отчество, год рождения, пол
- Второй родитель — Select из всех людей (по умолчанию
  второй родитель текущего человека, если он есть)
- Кнопка «Создать»

Оба — быстрый режим, без всех полей. Полное редактирование —
через PersonForm.

### 9.12. StatisticsPanel

Выдвигается справа (width 360px, transition 300ms).

Структура:
- Заголовок «Статистика» + кнопка закрытия
- Секции:
  1. **Общее:** всего людей, живых/мёртвых/неизвестно,
     мужчин/женщин/неизвестно
  2. **Продолжительность жизни:** средняя общая, у мужчин,
     у женщин
  3. **Родственники:** братья/сёстры, двоюродные, дяди/тёти,
     племянники, дети, внуки
  4. **Поколения:** количество поколений, распределение
     по поколениям (список «Поколение N: X человек»)
  5. **Папина ветка:** всего, средняя у мужчин, средняя
     у женщин
  6. **Мамина ветка:** аналогично

Каждая секция — заголовок + список пар «название: значение».
Стиль: бумага, моноширинный шрифт.

EmptyState, если людей нет.

Данные — GET /statistics через react-query. Кэш 5 минут,
инвалидация при мутациях людей.

### 9.13. SearchBar

Input в header, ширина ~300px (растягивается на мобильных).

Поведение:
- Debounce 300ms
- Фильтрация людей по подстроке в first_name + last_name
  (регистронезависимо)
- При выборе (клик или Enter на первом результате) —
  центрирование на ноде + подсветка (pulse 2 секунды)
- Выпадающий список под input с результатами (до 10)

Результаты:
- Аватар (маленький)
- ФИО
- Год рождения

Клик — центрирование:
- reactFlowInstance.fitView({ nodes: [{id}] }) или
  setCenter(x, y, { zoom: 1.2, duration: 500 })

### 9.14. Переключатели веток

Segmented control в header: «Всё» / «Папина» / «Мамина».

Активный — фон --accent, текст --paper-bg.
Неактивные — фон прозрачный, текст --ink.

При переключении:
- useBranchFilter возвращает отфильтрованный список людей
- TreeView пересчитывает раскладку
- Плавный transition (fade-out/fade-in)

### 9.15. Кнопка «+ Добавить человека»

Fixed bottom-right, круглая, 56px, фон --accent,
иконка «+».

Клик — открывает PersonModal в режиме создания
с пустой формой.

### 9.16. Обработка ошибок

- 401 → редирект на /auth (через react-query onError глобально)
- 400 → toast с сообщением от бэка
- 404 → toast «Не найдено»
- 409 → toast с текстом (email занят, нельзя удалить с детьми)
- 413 → toast «Файл слишком большой»
- 500 → toast «Ошибка сервера»
- Сетевые → toast «Проверьте соединение»

Формы:
- Ошибки валидации — под полями (react-hook-form)
- Ошибки бэка — toast или под общим полем формы

### 9.17. Адаптивность

Mobile-first не критичен, но не должно ломаться.

- < 768px: header сворачивается, SearchBar на всю ширину,
  кнопки веток в отдельном ряду; StatisticsPanel на всю
  ширину (overlay)
- 768–1024px: стандартный layout, StatisticsPanel 320px
- > 1024px: как описано

PersonModal:
- < 768px: fullscreen
- ≥ 768px: центрированная 720px

TreeView:
- На мобильных — уменьшенный зум по умолчанию (0.7)
- На десктопе — fitView на всё дерево

### 9.18. Производительность

- react-query кэширует /people (staleTime 60s)
- useMemo для layout и edges
- React.memo для PersonCard
- Виртуализация не нужна (деревья до нескольких сотен нод
  ReactFlow тянет)
- Изображения — loading="lazy"

### 9.19. Доступность

- Все интерактивные элементы с focus-visible
- Кнопки с aria-label
- Модалки: focus trap, Esc, aria-modal
- Формы: label связан с input
- Toast: role=status, aria-live=polite

  ## 10. Деплой

### 10.1. Docker Compose

Сервисы:

1. postgres
   - image: postgres:15-alpine
   - env: POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB
   - volume: pgdata:/var/lib/postgresql/data
   - healthcheck: pg_isready, interval 5s
   - restart: unless-stopped
   - наружу порт не публикуется

2. backend
   - build: ./backend
   - env: DB_HOST=postgres, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME,
     JWT_SECRET, CONFIG_PATH=/app/config.yaml, ENV
   - volume: uploads:/app/uploads, logs:/app/logs
   - depends_on: postgres (service_healthy)
   - healthcheck: wget http://localhost:8080/health, interval 10s
   - restart: unless-stopped
   - наружу порт не публикуется

3. frontend
   - build: ./frontend (multi-stage: node build → nginx static)
   - наружу порт не публикуется

4. nginx
   - image: nginx:1.25-alpine
   - volumes: ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro,
     frontend_dist:/usr/share/nginx/html:ro
   - ports: 80:80
   - depends_on: backend, frontend
   - restart: unless-stopped

Volumes: pgdata, uploads, logs, frontend_dist

### 10.2. Backend Dockerfile (multi-stage)

Stage 1 — builder:
- FROM golang:1.22-alpine
- WORKDIR /app
- COPY go.mod go.sum → go mod download
- COPY . .
- RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /app/bin/server ./cmd/server

Stage 2 — runtime:
- FROM alpine:3.19
- RUN apk add --no-cache ca-certificates tzdata wget
- WORKDIR /app
- COPY --from=builder /app/bin/server /app/server
- COPY --from=builder /app/migrations /app/migrations
- COPY --from=builder /app/config.yaml /app/config.yaml
- RUN mkdir -p /app/uploads/photos /app/logs
- EXPOSE 8080
- CMD ["/app/server"]

Миграции применяются на старте (goose.Up) перед запуском
HTTP-сервера.

### 10.3. Frontend Dockerfile (multi-stage)

Stage 1:
- FROM node:20-alpine
- WORKDIR /app
- COPY package*.json → npm ci
- COPY . . → npm run build

Stage 2:
- FROM nginx:1.25-alpine
- COPY --from=builder /app/dist /usr/share/nginx/html
- EXPOSE 80

### 10.4. Nginx конфигурация

upstream backend { server backend:8080; }

server {
  listen 80;
  client_max_body_size 6M;

  location / {
    root /usr/share/nginx/html;
    try_files $uri $uri/ /index.html;
    add_header Cache-Control "no-cache";
  }

  location /assets/ {
    root /usr/share/nginx/html;
    expires 1y;
    add_header Cache-Control "public, immutable";
  }

  location /api/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_read_timeout 60s;
  }

  location /uploads/ {
    proxy_pass http://backend;
    proxy_set_header Host $host;
    expires 1d;
  }

  add_header X-Content-Type-Options "nosniff" always;
  add_header X-Frame-Options "DENY" always;
  add_header Referrer-Policy "strict-origin-when-cross-origin" always;

  gzip on;
  gzip_types text/plain text/css application/json application/javascript;
  gzip_min_length 1024;
}

### 10.5. ENV и секреты

.env.example в корне со всеми переменными.
.env в .gitignore.
JWT_SECRET — минимум 64 символа (openssl rand -hex 32).

### 10.6. Первый запуск

1. cp .env.example .env → заполнить
2. docker compose up -d --build
3. Открыть http://localhost → /auth
4. Зарегистрироваться → / (пустое дерево)
5. Добавить первого человека → он становится корнем
   (root_person_id проставляется автоматически)
6. Добавлять родителей, детей, события, фото

### 10.7. Обновление

git pull → docker compose up -d --build.
Миграции применяются автоматически.

### 10.8. Бэкапы

- pgdata — volume, pg_dump по крону (в README)
- uploads — volume с фото

---

## 11. Тестирование

### 11.1. Backend: unit-тесты

Покрытие: минимум 70% на usecases.

Что тестируем:
- Usecases с моками repository:
  - person: Create, Update, Delete (с проверкой «есть дети»),
    Get, List
  - event: CRUD
  - auth: Register, Login, JWT-генерация
  - photo: валидация MIME, ресайз (с тестовыми изображениями)
  - statistics: все расчёты (возраст, средняя продолжительность,
    родственные категории, ветки)
- Утилиты:
  - Возраст: все комбинации (жив/мёртв/неизвестно,
    есть/нет года)
  - Родственные категории: подготовленное дерево → ожидаемые
    числа
  - Ветки: папина/мамина на тестовом дереве
- Валидация входных данных

Библиотеки: testify.

### 11.2. Backend: интеграционные тесты

Тег integration. testcontainers-go поднимает PostgreSQL 15.
Миграции прогоняются на старте. Между тестами TRUNCATE.

Что тестируем:
- Полный флоу register → login → доступ к /people
- Все эндпоинты: позитив и негатив (400, 401, 404, 409, 413)
- Изоляция: user A не видит людей user B (404)
- Удаление с детьми → 409
- Загрузка фото: MIME-проверка, ресайз, конвертация
- Статистика на подготовленном дереве (10-15 человек,
  3 поколения) — сравнение с ожидаемыми значениями
- FK: father_id не существует → 400
- JWT: истёкший → 401, чужой → 401

### 11.3. Backend: CI

.github/workflows/ci.yml.

Триггеры: push в main/dev, PR в main.

Шаги:
1. checkout
2. setup-go 1.22
3. cache go modules
4. go mod download
5. golangci-lint run ./...
6. go test ./... -race -coverprofile=coverage.out
7. go test ./... -tags=integration -race
8. go tool cover -func=coverage.out
9. Проверка покрытия ≥ 70%

Окружение: ubuntu-latest.

### 11.4. Frontend: тесты

Не пишем. Проверка вручную по чек-листу.

### 11.5. Что не тестируем

- Реальный рендер ReactFlow
- Реальный ресайз больших изображений (только логика)
- Nginx-конфиг

---

## 12. Приёмка

### 12.1. Backend — чек-лист

Аутентификация:
- [ ] POST /register создаёт user, ставит cookie, возвращает token
- [ ] Регистрация с занятым email → 409
- [ ] POST /login с верными → 200 + cookie
- [ ] POST /login с неверными → 401
- [ ] POST /logout → 204, cookie очищена
- [ ] Без cookie на приватном → 401
- [ ] Cookie: HttpOnly, SameSite=Strict, Path=/

Люди:
- [ ] GET /people → все люди пользователя с age
- [ ] GET /people/{id} → + life_events
- [ ] GET /people/{id} чужого → 404
- [ ] POST /people → 201, валидация
- [ ] POST с father_id несуществующим → 400
- [ ] POST с father_id = female → 400
- [ ] PUT /people/{id} → 200
- [ ] DELETE /people/{id} → 204, файл фото удалён
- [ ] DELETE с детьми → 409
- [ ] При создании первого человека → root_person_id проставлен

События:
- [ ] POST /people/{id}/events → 201
- [ ] PUT /events/{id} → 200
- [ ] DELETE /events/{id} → 204
- [ ] Событие чужого человека → 404

Фото:
- [ ] POST /people/{id}/photo с JPEG → 200, файл конвертирован
- [ ] С PNG → 200, конвертирован в JPEG
- [ ] С WEBP → 200
- [ ] С текстовым файлом → 400
- [ ] Файл > 5 МБ → 413
- [ ] Ресайз до 1000px по большей стороне
- [ ] Повторная загрузка перезаписывает файл
- [ ] DELETE /photo → 204, файл удалён, photo_path = null

Статистика:
- [ ] GET /statistics → 200 со всеми полями
- [ ] На подготовленном дереве — значения совпадают
- [ ] Возраст считается правильно для всех комбинаций
- [ ] Средняя продолжительность — только по людям
      с обоими годами
- [ ] Ветки отца/матери считаются корректно

Общее:
- [ ] GET /health → 200
- [ ] CORS: запрос с неверного origin отклоняется
- [ ] Логи в stdout + файл
- [ ] Единый формат ошибок { "error": "..." }

### 12.2. Frontend — чек-лист

Аутентификация:
- [ ] /auth показывает переключатель Вход/Регистрация
- [ ] Валидация форм
- [ ] Успешный вход → редирект на /
- [ ] Ошибка → сообщение

Дерево:
- [ ] При заходе на / загружаются люди
- [ ] Дерево рендерится через ReactFlow
- [ ] Зум и панорамирование работают
- [ ] Уровни строго горизонтальные
- [ ] Ноды — PersonCard с фото/силуэтом, ФИО, годами
- [ ] Цвет силуэта по полу
- [ ] Рёбра между родителями и детьми
- [ ] Клик на ноду → PersonModal

Модалка:
- [ ] Просмотр всех полей
- [ ] Фото крупно
- [ ] События списком
- [ ] Возраст
- [ ] Кнопки: Редактировать, Добавить родителей,
      Добавить ребёнка, Удалить, Закрыть
- [ ] Режим редактирования: все поля формы
- [ ] Валидация через react-hook-form + zod
- [ ] Сохранение → обновление дерева
- [ ] Удаление с подтверждением

Создание:
- [ ] Кнопка «+ Добавить человека» → модалка с пустой формой
- [ ] POST → дерево обновляется
- [ ] Первый человек становится корнем

События:
- [ ] В форме редактирования — список событий
- [ ] Добавление/удаление событий
- [ ] Сохранение → обновление

Фото:
- [ ] File input в форме
- [ ] Загрузка → фото обновляется в ноде и модалке
- [ ] Ошибка не-изображения → toast

Статистика:
- [ ] Кнопка «Статистика» → выдвигается панель
- [ ] Все секции заполнены
- [ ] EmptyState если пусто
- [ ] Закрытие панели

Поиск:
- [ ] Input в header
- [ ] Debounce 300ms
- [ ] Результаты в dropdown
- [ ] Выбор → центрирование на ноде + подсветка

Ветки:
- [ ] Segmented control: Всё / Папина / Мамина
- [ ] Переключение фильтрует дерево
- [ ] Плавный transition

Оформление:
- [ ] Палитра «старая бумага»
- [ ] Шрифт PT Mono
- [ ] Ноды с бумажным фоном
- [ ] Силуэты цветные по полу

Общее:
- [ ] Адаптивность от 320px (не ломается)
- [ ] 401 → редирект на /auth
- [ ] Toast-уведомления
- [ ] 404-страница

### 12.3. Интеграция

- [ ] docker compose up -d --build поднимает всё за < 3 мин
- [ ] Полный флоу: регистрация → добавить 5 человек (3 поколения)
      → фото → события → статистика → поиск → ветки
- [ ] Перезапуск контейнеров сохраняет данные
- [ ] 401 после истечения токена → редирект

### 12.4. Тестовые сценарии

1. Запустить docker compose up
2. Открыть http://localhost → /auth
3. Зарегистрироваться (test@example.com / password123)
4. Попасть на / (пустое дерево)
5. Нажать «+ Добавить человека» → создать себя (Иванов Иван)
   → он становится корнем, отображается на дереве
6. Клик на себя → PersonModal → «Добавить родителей» →
   создать отца (Иванов Пётр) и мать (Иванова Мария)
7. Дерево показывает три ноды: отец, мать на уровне -1,
   я на уровне 0
8. Клик на отца → «Добавить ребёнка» → создать брата
   (Иванов Сергей) → он на уровне 0, рядом со мной
9. Добавить событие отцу: 1945 — «Родился в Москве»
10. Загрузить фото отцу
11. Открыть статистику → проверить все числа
12. Ввести «Иван» в поиск → подсветка на нодах
13. Переключить на «Папина ветка» → дерево фильтруется
14. Клик на себя → «Добавить ребёнка» → создать сына
    (Иванов Алексей) → уровень +1
15. В статистике обновились дети и внуки

---

## 13. Глоссарий

- Person — человек в дереве (родственник)
- LifeEvent — событие жизни (год + описание)
- Root person — «корень» дерева, владелец; определяется
  через users.root_person_id или автоматически
- Generation — номер поколения относительно корня
  (0 = корень, -1 = родители, +1 = дети)
- Cluster — группа людей на одном уровне, объединённых
  общим предком
- Branch (fathers/mothers) — подмножество дерева, связанное
  с отцом или матерью корня
- Siblings — все люди на уровне 0, кроме корня (по исходному ТЗ);
  в реализации делим на siblings (общие родители) и cousins
  (остальные)
- JWT — JSON Web Token, передаётся в HttpOnly cookie
- SameSite=Strict — защита от CSRF через cookie
- DetectedContentType — MIME, определённый по магическим байтам
- ReactFlow — библиотека для рендера графа
- react-query — библиотека для серверного стейта
- zod — схема валидации

---

## 14. Что вне MVP (backlog)

### Функциональность
- Супруг как структурная связь (не текст) — отдельная таблица
  marriages
- Несколько корней / несколько деревьев на пользователя
- Приглашение родственников (share-ссылки)
- Комментарии к людям (не события)
- Загрузка нескольких фото на человека
- Хронологическая лента всех событий дерева
- Экспорт дерева (GEDCOM, PDF, PNG)
- Импорт GEDCOM
- Проверка циклов при создании родителей
- Автоматическое определение корня по эвристике
  (центр дерева)
- Drag-and-drop нод (переопределение раскладки вручную)
- Мини-карта дерева (ReactFlow MiniMap)
- Тёмная тема
- Мобильная оптимизация
- Мультиязычность

### Технические
- Refresh-токены
- Восстановление пароля по email
- S3-хранилище для фото
- Websocket-уведомления
- Полнотекстовый поиск по событиям и местам
- Индексы для быстрого поиска (trigram)
- Виртуализация графа для больших деревьев (> 1000 нод)
- Кэширование статистики (материализованные представления)
- Аудит-лог изменений

### UI
- Светлая/тёмная тема с переключателем
- Анимация появления нод при фильтрации
- Кастомные edge-компоненты (объединение родителей)
- Фото-галерея (если будет несколько фото)
- Rich-text редактор для описаний

---

## 15. Итог

После завершения:

- Работающий mytreeresearch — веб-приложение для ведения
  личного генеалогического дерева
- Бэкенд на Go + Gin + PostgreSQL с полным API
- Фронтенд на React + ReactFlow с интерактивным деревом
- JWT в HttpOnly cookie, SameSite=Strict
- Фото конвертируются в JPEG и ресайзятся
- Статистика с полным набором метрик
- Оформление «старая бумага» с чертёжным шрифтом
- Тесты покрывают usecases и все эндпоинты
- Docker Compose для запуска одной командой
- README с инструкциями