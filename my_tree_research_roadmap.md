# ROADMAP: mytreeresearch

Пошаговый план разработки. Каждый этап самодостаточен: на входе —
предыдущие этапы, на выходе — работающий кусок с критериями
готовности.

Формат работы с ИИ:
1. Открыть TZ_mytreeresearch.md
2. Открыть ROADMAP_mytreeresearch.md, найти текущий этап
3. Скормить ИИ промпт этапа
4. Получить код, проверить по критериям
5. Прогнать тесты
6. Перейти к следующему этапу

Если ИИ пытается забежать вперёд — остановить и напомнить
про границы этапа.

---

## Этап 0. Инициализация проекта

**Цель:** скелет монорепо, Docker Compose, healthcheck, пустые
приложения бэка и фронта, CI-заглушка.

**Задачи:**
- Структура папок по TZ §2.2
- backend/go.mod (module github.com/yourname/mytreeresearch/backend,
  Go 1.22)
- backend/cmd/server/main.go — HTTP-сервер на Gin, только GET /health
- backend/internal/config — загрузка config.yaml + ENV
- backend/pkg/logger — заглушка логгера на slog
- backend/Dockerfile (multi-stage, TZ §10.2)
- backend/config.yaml с дефолтами
- frontend/ — Vite + React, пустая App.jsx с заголовком
  mytreeresearch
- frontend/Dockerfile, vite.config.js (proxy /api → backend:8080
  в dev)
- nginx/nginx.conf (TZ §10.4)
- docker-compose.yml (postgres + backend + frontend + nginx, volumes)
- .env.example со всеми переменными
- .gitignore, README.md (минимальный)
- .github/workflows/ci.yml — checkout + go build + go vet
- Makefile: make up, make down, make logs, make test, make build

**Критерии готовности:**
- docker compose up -d --build поднимает 4 контейнера
- http://localhost/health → {"status":"ok","db":"ok"}
- http://localhost открывает фронт с заголовком
- Логи backend пишутся в stdout

**Промпт для ИИ:**
«Реализуй этап 0 из ROADMAP_mytreeresearch.md. Следуй
TZ_mytreeresearch.md разделы: 2.2, 2.3, 2.4, 10. Создай все файлы,
Dockerfile, docker-compose, nginx.conf, config.yaml, Makefile.
Код на Go 1.22 с Gin, фронт на Vite + React + JSX.»

---

## Этап 1. Модель данных и миграции

**Цель:** таблицы users, people, life_events. Триггер updated_at.
Слой репозиториев.

**Задачи:**
- backend/migrations/0001_users.sql — users, функция set_updated_at
- backend/migrations/0002_people.sql — people, индексы, триггер
- backend/migrations/0003_life_events.sql — life_events, индексы
- backend/internal/db/postgres.go — пул через pgx/stdlib,
  применение миграций (goose.Up на старте)
- backend/internal/domain/ — user.go, person.go, life_event.go,
  statistics.go
- backend/internal/repository/ — user_repo.go, person_repo.go,
  event_repo.go (интерфейсы + реализации)
- Все CRUD-методы, List, GetByID с проверкой user_id
- WithTx для транзакций

**Критерии готовности:**
- Миграции применяются идемпотентно
- Все таблицы и индексы созданы
- Триггер updated_at работает
- Репозитории покрыты unit-тестами

**Тесты:**
- testcontainers-go поднимает Postgres, прогоняет миграции
- CRUD каждой сущности, проверка изоляции по user_id
- Каскады (ON DELETE)

**Промпт для ИИ:**
«Этап 1. TZ §3, §8.1. Goose-миграции, pgx/stdlib, репозитории
с интерфейсами. Интеграционные тесты на testcontainers-go.»

---

## Этап 2. Аутентификация

**Цель:** register, login, logout, JWT в HttpOnly cookie,
middleware auth.

**Задачи:**
- backend/internal/delivery/jwt/jwt.go — генерация, валидация
- backend/internal/usecases/auth_usecase.go — Register, Login
- backend/internal/delivery/handlers/auth_handler.go —
  3 эндпоинта (TZ §4.1, §4.2)
- backend/internal/delivery/middleware/auth.go — проверка cookie,
  извлечение user_id в контекст
- backend/internal/delivery/middleware/cors.go
- backend/internal/delivery/middleware/logger.go — логирование
  запросов (метод, путь, статус, время, request_id)
- Cookie: HttpOnly, SameSite=Strict, Path=/, Max-Age,
  Secure в prod
- bcrypt cost 12

**Критерии готовности:**
- register → user в БД, cookie в ответе
- login → 200 + cookie, неверные данные → 401
- logout → 204, cookie очищена
- Без cookie на приватном → 401
- Истёкший токен → 401
- CORS работает для разрешённых origin

**Тесты:**
- Unit: auth_usecase с моками repo
- Integration: все 3 эндпоинта, cookie, 401

**Промпт для ИИ:**
«Этап 2. TZ §4.1, §4.2, §5.11, §5.12, §6. JWT HS256,
bcrypt cost 12, cookie с SameSite=Strict. Middleware auth,
CORS, logger.»

---

## Этап 3. Люди: CRUD

**Цель:** все эндпоинты для people.

**Задачи:**
- backend/internal/usecases/person_usecase.go — Create, Update,
  Delete, Get, List
- backend/internal/delivery/handlers/person_handler.go
  (TZ §4.3)
- Валидация входных данных (TZ §5.2)
- Вычисление age при отдаче (TZ §5.3)
- Проверка принадлежности user_id
- Проверка отца/матери (TZ §5.9)
- Проверка «есть дети» при удалении (TZ §5.8)
- Логика root_person_id: при создании первого человека
  у пользователя — установить

**Критерии готовности:**
- GET /people → все люди с age
- GET /people/{id} → + life_events
- GET чужого → 404
- POST → 201, валидация, проверка родителей
- PUT → 200
- DELETE → 204, 409 если есть дети
- Первый человек становится корнем

**Тесты:**
- Integration: все эндпоинты, позитив/негатив
- Отдельно: удаление с детьми → 409
- Отдельно: создание с несуществующим отцом → 400
- Отдельно: чужой человек → 404
- Unit: вычисление возраста для всех комбинаций

**Промпт для ИИ:**
«Этап 3. TZ §4.3, §5.2, §5.3, §5.8, §5.9. Все проверки
в usecase. Age вычисляется на лету.»

---

## Этап 4. События жизни

**Цель:** CRUD событий.

**Задачи:**
- backend/internal/usecases/event_usecase.go
- backend/internal/delivery/handlers/event_handler.go
  (TZ §4.4)
- Проверка принадлежности: событие → person → user_id
- Валидация (год, description, order_number)

**Критерии готовности:**
- POST /people/{id}/events → 201
- PUT /events/{id} → 200
- DELETE /events/{id} → 204
- Чужое событие → 404
- Событие несуществующего person → 404

**Тесты:**
- Integration на все эндпоинты
- Отдельно: чужое событие

**Промпт для ИИ:**
«Этап 4. TZ §4.4, §5.2. Проверка принадлежности через JOIN
в репозитории.»

---

## Этап 5. Загрузка фото

**Цель:** POST/DELETE фото, конвертация в JPEG, ресайз.

**Задачи:**
- backend/internal/usecases/photo_usecase.go
- backend/internal/delivery/handlers/photo_handler.go
  (TZ §4.5)
- upload.go — валидация MIME через http.DetectContentType,
  декодирование, ресайз до max_dimension, конвертация в JPEG
  quality 85, сохранение
- disintegration/imaging для ресайза
- Путь: uploads/photos/{user_id}/{person_id}.jpg
- Перезапись существующего файла
- При DELETE — удаление файла и обнуление photo_path
- Раздача /uploads/* через Gin static

**Критерии готовности:**
- POST с JPEG/PNG/WebP → 200, конвертация в JPEG, ресайз
- POST с текстовым файлом → 400
- Файл > 5 МБ → 413
- Повторная загрузка перезаписывает
- DELETE → 204, файл удалён
- GET /uploads/photos/... → 200

**Тесты:**
- Unit: upload валидация, ресайз (тестовый JPEG)
- Integration: загрузка, лимиты, удаление

**Промпт для ИИ:**
«Этап 5. TZ §4.5, §5.10. disintegration/imaging.
MaxBytesReader для размера. DetectContentType для MIME.
Тесты с реальными тестовыми картинками.»

---

## Этап 6. Статистика

**Цель:** GET /statistics со всеми метриками.

**Задачи:**
- backend/internal/usecases/statistics_usecase.go
- backend/internal/delivery/handlers/statistics_handler.go
  (TZ §4.6)
- Расчёты:
  - Общие счётчики (total, alive/dead/unknown,
    male/female/unknown)
  - Средняя продолжительность жизни (TZ §5.4)
  - Родственные категории (TZ §5.6): siblings, cousins,
    uncles_aunts, nephews, children, grandchildren
  - Поколения: BFS от корня, generations_count,
    people_by_generation
  - Ветки отца и матери (TZ §5.7): BFS, исключения,
    средние продолжительности
- Корень: users.root_person_id, если null — человек без родителей
  с минимальным id

**Критерии готовности:**
- GET /statistics → 200 со всеми полями
- На подготовленном дереве (10-15 человек, 3 поколения) —
  значения совпадают с ожидаемыми
- Если корень не определён — счётчики 0/null, но ответ 200
- Ветки считаются корректно на тестовом дереве

**Тесты:**
- Unit: каждый расчёт на маленьком дереве
- Integration: полный запрос на большом дереве

**Промпт для ИИ:**
«Этап 6. TZ §4.6, §5.4–5.7. Подготовь тестовое дерево
(10-15 человек, 3 поколения, разные gender, разные года,
оба родителя известны). Сравни результаты с ожидаемыми.
BFS для поколений и веток.»

---

## Этап 7. Swagger, логи, обработка ошибок

**Цель:** довести до продакшн-качества.

**Задачи:**
- swaggo/swag — аннотации на все хендлеры
- swag init при сборке, docs/ в репо
- /swagger/* — только в dev
- Единый respondError (TZ §7)
- Разбор pgconn.PgError → HTTP-код (TZ §7.3)
- Логгер: формат TZ §6.1, ротация по 100 МБ, stdout + file
- Логирование всех действий (TZ §6.2)

**Критерии готовности:**
- Swagger UI открывается в dev, все эндпоинты описаны
- Ошибки везде в едином формате { "error": "..." }
- Логи в /app/logs/app.log, ротация работает

**Тесты:** unit на парсинг PgError, на формат логов.

**Промпт для ИИ:**
«Этап 7. TZ §6, §7. Swag-аннотации. Ротация логов — своя
реализация без внешних зависимостей.»

---

## Этап 8. Frontend: скелет, роутинг, дизайн-система

**Цель:** каркас SPA: роутер, react-query, дизайн-система, layout.

**Задачи:**
- React Router v6 с RequireAuth, RequireGuest
- api/client.js — fetch с credentials
- styles/variables.css — палитра, шрифты (TZ §9.4)
- Компоненты: Button, Input, Textarea, Select, Checkbox, Modal,
  Card, Badge, Spinner, Toast, EmptyState
- AuthContext (или просто состояние в react-query)
- App.jsx с маршрутами /auth и /
- Bootstrap: чтение cookie / вызов /people при старте

**Критерии готовности:**
- /auth и / рендерятся (заглушки)
- Все компоненты дизайн-системы работают
- Тёмная палитра «старая бумага», шрифт PT Mono
- 401 → редирект на /auth

**Промпт для ИИ:**
«Этап 8. TZ §9.1–9.5. CSS Modules. Шрифт PT Mono из Google
Fonts в index.html. Все компоненты — отдельные файлы
в components/.»

---

## Этап 9. Frontend: AuthPage

**Цель:** вход и регистрация.

**Задачи:**
- Компонент-переключатель Вход/Регистрация (два таба)
- LoginForm и RegisterForm на react-hook-form + zod
- api.auth.login, api.auth.register, api.auth.logout
- После успеха — invalidate react-query, редирект на /
- Если уже авторизован — редирект на /auth → /

**Критерии готовности:**
- Переключение работает
- Валидация клиента
- Успешный вход → /
- Ошибка → сообщение под формой

**Промпт для ИИ:**
«Этап 9. TZ §9.5. react-hook-form + zod. Все поля формы,
валидация, обработка ошибок.»

---

## Этап 10. Frontend: TreeView — раскладка и рендер

**Цель:** граф на ReactFlow с самописной раскладкой.

**Задачи:**
- utils/treeLayout.js — BFS по поколениям, кластеризация,
  сортировка, координаты (TZ §9.9)
- utils/treeFilter.js — фильтрация по веткам (всё / папина /
  мамина)
- hooks/useTreeLayout.js — useMemo(layout)
- components/TreeView/TreeView.jsx — ReactFlow с кастомной нодой
- components/PersonCard/PersonCard.jsx — нода с Avatar
- components/PersonCard/Avatar.jsx — фото или силуэт по полу
- react-query: GET /people
- TreePage — сборка: header, TreeView, кнопки веток

**Критерии готовности:**
- Дерево рендерится через ReactFlow
- Зум и панорамирование работают
- Уровни горизонтальные
- Ноды с фото/силуэтом, ФИО, годами
- Рёбра между родителями и детьми
- Переключение веток фильтрует дерево

**Промпт для ИИ:**
«Этап 10. TZ §9.6–9.9, §9.14. Раскладка — самописная,
ReactFlow только рендерит. Начни с простой раскладки (уровни
по вертикали, ноды по горизонтали), потом добавь
кластеризацию. Мокай данные, чтобы отладить раскладку
до подключения API.»

---

## Этап 11. Frontend: PersonModal и формы

**Цель:** модалка просмотра/редактирования/создания,
добавление родителей и детей, фото, события.

**Задачи:**
- PersonModal: переключение между view и edit
- PersonView — все поля (TZ §9.10.1)
- PersonForm — форма редактирования (TZ §9.10.2),
  react-hook-form + zod
- EventsList — список событий с добавлением/удалением
- AddParentsForm, AddChildForm (TZ §9.11)
- Загрузка фото через file input
- api.people.create, update, delete, uploadPhoto,
  deletePhoto; api.events.create, update, delete
- Кнопка «+ Добавить человека» в TreePage

**Критерии готовности:**
- Клик на ноду → модалка просмотра
- Все поля показаны
- Кнопки: Редактировать, Добавить родителей, Добавить ребёнка,
  Удалить, Закрыть
- Режим редактирования: форма с валидацией
- События редактируются
- Фото загружается и обновляется
- Создание нового человека работает
- После сохранения — дерево обновляется

**Промпт для ИИ:**
«Этап 11. TZ §9.10, §9.11. Самый объёмный этап. Разбей
на подкомпоненты. PersonForm — вся валидация через zod.
После мутаций — invalidateQueries(['people']).»

---

## Этап 12. Frontend: статистика, поиск, финальная полировка

**Цель:** StatisticsPanel, SearchBar, все пустые состояния,
README.

**Задачи:**
- StatisticsPanel (TZ §9.12) — выдвижная панель, все секции
- SearchBar (TZ §9.13) — debounce, dropdown, центрирование
  на ноде, подсветка
- Пустые состояния: пустое дерево, пустая статистика
- Toast-уведомления для ошибок
- 404-страница
- README.md со скриншотами
- Финальный прогон чек-листа TZ §12

**Критерии готовности:**
- Статистика отображается корректно
- Поиск центрирует на ноде с анимацией
- Пустое дерево → приглашение добавить первого человека
- Ошибки → toast
- README полный

**Промпт для ИИ:**
«Этап 12. TZ §9.12, §9.13, §9.16. Финальная проверка
по чек-листу TZ §12. README.»

---

## Этап 13. Тесты бэкенда

**Цель:** покрытие unit и integration, CI.

**Задачи:**
- Unit-тесты usecases (auth, person, event, photo, statistics)
- Unit-тесты расчёта возраста
- Unit-тесты родственных категорий и веток (на тестовом
  дереве в памяти)
- Integration-тесты всех хендлеров через testcontainers
- Тесты изоляции (user A не видит user B)
- Тесты каскадов, FK, UNIQUE
- Обновить CI: go test + integration + проверка покрытия

**Критерии готовности:**
- make test — unit зелёные
- make test-integration — integration зелёные
- go test -race без гонок
- Покрытие usecases ≥ 70%
- CI зелёный

**Промпт для ИИ:**
«Этап 13. TZ §11. Подготовь тестовое дерево для статистики.
Покрой все расчёты. Интеграционные тесты — каждый эндпоинт
и каждая ошибка.»

---

## Этап 14. Интеграция, полировка, README

**Цель:** довести до приёмки.

**Задачи:**
- Прогон чек-листа TZ §12
- Прогон e2e вручную по сценариям TZ §12.4
- Багфиксы
- README.md: описание, стек, установка, ENV, команды,
  скриншоты, инструкция по замене шрифта на ГОСТ
- Проверка CI
- Проверка покрытия
- docker compose up с нуля
- Финальный golangci-lint

**Критерии готовности:**
- Все чек-листы пройдены
- CI зелёный
- README позволяет поднять проект за < 5 минут
- Нет TODO в коде

**Промпт для ИИ:**
«Этап 14. TZ §12. Финальная полировка. README.»

---

## Сводная таблица этапов

| Этап | Название                              | Зависит от |
|------|---------------------------------------|------------|
| 0    | Инициализация проекта                 | —          |
| 1    | Модель данных и миграции              | 0          |
| 2    | Аутентификация                        | 1          |
| 3    | Люди: CRUD                            | 2          |
| 4    | События жизни                         | 3          |
| 5    | Загрузка фото                         | 4          |
| 6    | Статистика                            | 5          |
| 7    | Swagger, логи, ошибки                 | 6          |
| 8    | Frontend: скелет, дизайн-система      | 7          |
| 9    | Frontend: AuthPage                    | 8          |
| 10   | Frontend: TreeView                    | 9          |
| 11   | Frontend: PersonModal и формы         | 10         |
| 12   | Frontend: статистика, поиск, полировка| 11         |
| 13   | Тесты бэкенда                         | 6, 12      |
| 14   | Интеграция, полировка, README         | 13         |

Этап 13 (тесты) можно вести параллельно с 8–12 (фронт),
если есть возможность распараллелить.

---

## Как пользоваться

Для каждого этапа:
1. Открыть TZ_mytreeresearch.md и ROADMAP_mytreeresearch.md
2. Скопировать промпт из этапа
3. Добавить: «Следуй TZ_mytreeresearch.md, разделы указаны
   в промпте. Не выходи за рамки этапа. Если что-то не описано
   в TZ — спроси.»
4. Проверить результат по критериям готовности
5. Прогнать тесты (для бэкенд-этапов)
6. Закоммитить (Conventional Commits)

Если ИИ забегает вперёд — остановить и напомнить про границы.

Для быстрого результата можно объединять:
- 0+1 — скелет + БД
- 2+3 — auth + люди
- 4+5+6 — события + фото + статистика
- 8+9 — скелет фронта + auth
- 10+11 — дерево + модалка