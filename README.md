# Expeditions: платформа для клубов и организаторов походов

Full Stack проект: веб-платформа, где клубы и организаторы походов и туров
заводят свою организацию, публикуют события и ведут запись участников с
листом ожидания, явкой и отметками за неявку.

- **Команда:** индивидуальный проект, автор - Андрей.
- **Курс:** Full Stack Development, Narxoz University.
- **Запуск:** локально, одной командой через Docker Compose (раздел «Запуск»).

Проект вырос из сайта студенческого горного клуба Step Up, который полгода
работал на Supabase с живыми участниками. Для этой работы бэкэнд переписан на
Go, а фронт клуба переведён на новый API и расширен до многих организаций.
Прежнее описание клуба лежит в [docs/STEPUP.md](docs/STEPUP.md).

## Проблема и пользователи

Клубы и турорганизаторы ведут запись в мессенджерах и таблицах. На
популярный выход места разбирают за минуты, потом половина отменяется
накануне, очередь двигают руками, лидер на маршруте не знает, кому звонить
при ЧП. Платформа решает это одним местом для записи с честной очередью и
правилами.

| Кто | Что делает |
|---|---|
| Гость | Смотрит организации и события, регистрируется |
| Участник | Заполняет анкету и контакт на случай ЧП, записывается, отменяет запись, отмечает снаряжение |
| Лидер организации | Создаёт и публикует события, видит состав с контактами, отмечает явку, ведёт очередь |
| Админ организации | Всё, что лидер, плюс участники, роли, приём в организацию, бланки расписок |
| Админ платформы | Управляет пользователями платформы и их ролями, удаляет аккаунты |

## Цель и задачи

Цель - рабочая система записи на события, которой можно пользоваться без
ручного учёта. Задачи:

1. Регистрация, вход по паролю, токены с обновлением.
2. Организации с ролями внутри каждой.
3. События с полным CRUD, публикацией и отменой.
4. Запись без перебора мест при одновременных нажатиях, очередь, рубеж отмены.
5. Явка в две фазы и отметки за позднюю отмену и неявку по правилам организации.
6. Файлы: фото событий, аватары, бланки расписок.
7. Тесты всех уровней и запуск одной командой.

## Требования

### Функциональные

| ID | Требование курса | Где реализовано |
|---|---|---|
| F1 | Регистрация, вход, выход | `/login`, `/auth/register`, `/auth/login`, `/auth/logout`, обновление токена `/auth/refresh` |
| F2 | Минимум две роли | Роль платформы `user` / `admin` и роль в организации `participant` / `leader` / `admin` |
| F3 | CRUD главной сущности | События: создание, просмотр, правка, удаление черновика, публикация и отмена |
| F4 | Связанные данные | Организация → события → записи → явка, пользователь → членство в организациях |
| F5 | Поиск, фильтры, пагинация | Каталог организаций с поиском и страницами, `/api/v1/events` с фильтрами, сортировкой и страницами, справочник участников с фильтрами |
| F6 | Проверка на клиенте и сервере | Zod и атрибуты полей на фронте, проверка в сервисах Go с ошибками по полям |
| F7 | Состояния интерфейса | Загрузка (`loading.tsx`, `aria-busy`), успех, пусто, ошибки валидации и API, общая страница ошибки |
| F8 | Администрирование | Раздел управления организацией и раздел пользователей платформы `/admin/users` |

### Нефункциональные

- Пароли только хешем bcrypt, refresh-токены только хешем SHA-256.
- Access-токен живёт 15 минут, refresh 7 дней и меняется при каждом обновлении.
  Повтор отозванного refresh гасит все сессии пользователя.
- Токены хранятся в httpOnly-куках: браузерный JS их не видит.
- Ошибки API одного формата, без внутренних подробностей.
- Запросы к базе только через GORM с параметрами, без склейки SQL.
- Схема меняется только миграциями, данные для показа отдельным seed.
- Телефоны, контакты ЧП, токены и пароли не пишутся в логи.
- Интерфейс работает на телефоне, есть светлая и тёмная тема, три языка.

## Основные сценарии

1. **Новичок.** Регистрируется, выбирает организацию в каталоге, заполняет
   анкету с контактом на случай ЧП и записывается на открытое для новичков
   событие. Видит место сбора, которое скрыто от незаписанных.
2. **Лидер.** Создаёт черновик события, публикует его, следит за составом и
   очередью, накануне собирает чат, в день выхода отмечает явку.
3. **Очередь.** Мест нет - человек встаёт в лист ожидания. Кто-то отменил
   запись до рубежа - первый в очереди получает место сам. После закрытия
   записи очередь стоит, и лидер берёт из неё руками.
4. **Отметки.** Поздняя отмена и неявка дают отметки с весами из настроек
   организации. Набравший порог получает только очередь, пока отметки не
   истекут или лидер не снимет их по уважительной причине.
5. **Админ.** Принимает людей по заявке, коду или списку номеров, назначает
   лидеров, блокирует нарушителей.

## Технологии

| Часть | Выбор | Почему |
|---|---|---|
| Бэкэнд | Go 1.27, Gin | Стек стажировки по Go; Gin - самый распространённый веб-фреймворк Go |
| Доступ к базе | GORM, Goose | ORM с параметризованными запросами; миграции SQL-файлами, встроены в бинарник |
| База | PostgreSQL 17 | Транзакции и блокировка строк для записи без перебора мест |
| Файлы | MinIO (S3) | S3-совместимое хранилище, поднимается в Docker рядом с базой |
| Аутентификация | JWT (golang-jwt), bcrypt | Свой вход для этой версии; в дипломе - Keycloak |
| Документация API | swaggo, Swagger UI | Описание генерируется из комментариев к хендлерам |
| Логи | logrus | Уровни ERROR, INFO, DEBUG, JSON в контейнере |
| Тесты бэкэнда | Testify, Mockery, testcontainers-go | Моки репозиториев для сервисов, настоящий Postgres для интеграционных |
| Фронт | Next.js 16, React 19, Tailwind, Zod | Готовый фронт Step Up, переведённый на новый API |
| E2E | Playwright | Сценарий пользователя в настоящем браузере |
| Инфраструктура | Docker, Docker Compose | Вся система одной командой |

## Архитектура

```mermaid
flowchart LR
  B[Браузер] -->|HTML, server actions| F[Next.js<br/>frontend :3000]
  F -->|REST JSON + Bearer| A[Go API<br/>backend :8080]
  F -->|/media/*| A
  A -->|GORM| P[(PostgreSQL)]
  A -->|S3| M[(MinIO)]
```

Браузер ходит только на фронт. Сервер Next берёт токен из httpOnly-куки и
идёт в API; `proxy.ts` обновляет токен до рендера, если он истекает. Файлы
отдаются через `/media`, поэтому адрес хранилища наружу не виден.

Бэкэнд слоистый, по схеме стажировки:

```mermaid
flowchart LR
  H[handler<br/>Gin, DTO] --> S[service<br/>правила и права] --> R[repository<br/>GORM] --> D[(PostgreSQL)]
  MW[middleware<br/>токен, ошибки, логи, CORS] --> H
  S --> ST[storage<br/>MinIO]
```

## Модули

**Бэкэнд** (`backend/`):

| Пакет | Что внутри |
|---|---|
| `cmd/api` | Точка входа: конфиг, миграции, seed, запуск сервера |
| `internal/app` | Сборка приложения: репозитории, сервисы, роутер; её же берут тесты |
| `internal/handler` | Хендлеры Gin и маршруты, описание для Swagger |
| `internal/middleware` | id запроса, журнал, перехват паники, единые ошибки, проверка токена, CORS |
| `internal/service` | Бизнес-правила: вход, профиль, организации, членство, события, запись, явка, отметки, файлы, снаряжение, админ платформы |
| `internal/repository` | Запросы GORM, транзакции через контекст |
| `internal/model` | Сущности и read-модели |
| `internal/dto` | Тела запросов и ответов API |
| `internal/auth` | bcrypt и JWT |
| `internal/storage` | MinIO |
| `migrations`, `seed` | Схема и демо-данные, goose |
| `tests` | Интеграционные и API-тесты |

**Фронт** (`frontend/`): страницы в `src/app/[lang]`, серверные действия в
`src/app/actions`, клиент API в `src/lib/api`, запросы в `src/lib`,
компоненты в `src/components`, E2E в `e2e/`.

## Модель данных

```mermaid
erDiagram
  USERS ||--o{ EMERGENCY_CONTACTS : has
  USERS ||--o{ REFRESH_TOKENS : has
  USERS ||--o{ ORGANIZATION_MEMBERS : joins
  ORGANIZATIONS ||--o{ ORGANIZATION_MEMBERS : has
  ORGANIZATIONS ||--|| ORGANIZATION_SETTINGS : has
  ORGANIZATIONS ||--o{ INVITE_CODES : issues
  ORGANIZATIONS ||--o{ KNOWN_MEMBER_PHONES : keeps
  ORGANIZATIONS ||--o{ WAIVER_FORMS : keeps
  ORGANIZATIONS ||--o{ GEAR_ITEMS : defines
  ORGANIZATIONS ||--o{ EVENTS : runs
  EVENTS ||--o{ EVENT_LEADERS : "led by"
  EVENTS ||--o{ REGISTRATIONS : has
  EVENTS ||--o{ ATTENDANCE : has
  EVENTS ||--o{ STRIKE_EXCUSES : has
  EVENTS ||--o{ EVENT_PHOTOS : has
  USERS ||--o{ REGISTRATIONS : makes
  USERS ||--o{ USER_GEAR : owns
  GEAR_ITEMS ||--o{ USER_GEAR : "marked in"

  USERS {
    uuid id PK
    text email UK
    text password_hash
    text platform_role
    text full_name
    text phone UK
    date birth_date
  }
  ORGANIZATIONS {
    uuid id PK
    text slug UK
    text name
    text city
  }
  ORGANIZATION_MEMBERS {
    uuid organization_id PK
    uuid user_id PK
    text role
    text status
    timestamptz banned_at
  }
  EVENTS {
    uuid id PK
    uuid organization_id FK
    text slug UK
    text type
    text status
    smallint category
    timestamptz starts_at
    int capacity
    uuid leader_id FK
  }
  REGISTRATIONS {
    uuid id PK
    uuid event_id FK
    uuid user_id FK
    text status
    int waitlist_pos
    bool as_leader
    bool was_late_cancel
  }
  ATTENDANCE {
    uuid id PK
    uuid event_id FK
    uuid user_id FK
    text result
  }
```

Полная схема с ограничениями - в
[backend/migrations/00001_init.sql](backend/migrations/00001_init.sql).
Ключевые решения:

- Одна активная запись на человека и событие держится частичным уникальным
  индексом, а не проверкой в коде.
- Отметки не хранятся, а считаются из записей и явки при чтении: правило
  поменяли - и все отметки сразу посчитаны по новому.
- Статусы - `text` с `check`, их проще менять миграцией, чем enum.

## API

Swagger UI: http://localhost:8080/swagger/index.html после запуска, файлы
описания - [backend/docs/swagger.yaml](backend/docs/swagger.yaml).

Все ответы JSON. Ошибка всегда одного вида:

```json
{ "error": { "code": "MEMBERS_ONLY", "message": "Событие только для участников организации", "fields": {} } }
```

| Группа | Основные маршруты |
|---|---|
| Вход | `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`, `PUT /auth/password` |
| Профиль | `GET /me`, `PUT /me/profile`, `PUT /me/avatar`, `GET /me/events`, `DELETE /me` |
| Организации | `GET /orgs?q&limit&offset`, `POST /orgs`, `GET/PATCH/DELETE /orgs/{org}`, `/orgs/{org}/stats`, `/team` |
| Членство | `/orgs/{org}/membership/request`, `/membership/code`, `/members/directory`, `/members/{id}/role`, `/ban` |
| События | `GET /events?q&org&category&type&scope&limit&offset`, `POST /orgs/{org}/events`, `GET/PUT/DELETE /events/{id}`, `/publish`, `/cancel` |
| Запись | `POST/DELETE /events/{id}/registration`, `/roster`, `/participants`, `/waitlist/{user}/take` |
| Явка и отметки | `PUT /events/{id}/attendance/{user}`, `/attendance/complete-all`, `/excuses`, `/orgs/{org}/strikes` |
| Файлы | `POST /events/{id}/photos`, `PUT /orgs/{org}/waivers/{kind}`, `GET /media/{key}` |
| Админ платформы | `GET /admin/users`, `PUT /admin/users/{id}/role`, `DELETE /admin/users/{id}` |

## Запуск

Нужны Docker с Docker Compose и OpenSSL.

```bash
./scripts/init-env.sh
```

```bash
docker compose up --build
```

Первая команда создаёт `.env` со случайными секретами, вторая поднимает
PostgreSQL, MinIO, бэкэнд и фронт. Бэкэнд при старте сам применяет миграции и
демо-данные, бакет MinIO создаётся автоматически.

| Что | Адрес |
|---|---|
| Сайт | http://localhost:3000 |
| API | http://localhost:8080/api/v1 |
| Swagger | http://localhost:8080/swagger/index.html |
| Консоль MinIO | http://localhost:9001 (логин `expedition`, пароль - `MINIO_PASSWORD` из `.env`) |

Остановить: `docker compose down`. Стереть базу и файлы: `docker compose down -v`.

### Без Docker для фронта и бэкэнда

Базу и MinIO всё равно удобнее держать в Docker: `docker compose up postgres minio`.
Бэкэнд: скопировать `backend/.env.example` в `backend/.env`, заполнить
секреты и выполнить `make run` в `backend/`. Фронт: Node 24, `npm ci` и
`npm run dev` в `frontend/` с `API_URL=http://localhost:8080`.

## Переменные окружения

Корневой `.env` для Docker Compose:

| Переменная | Назначение |
|---|---|
| `POSTGRES_PASSWORD` | Пароль базы приложения |
| `MINIO_PASSWORD` | Пароль MinIO |
| `JWT_SECRET` | Ключ подписи токенов, не короче 32 символов |

Бэкэнд (`backend/.env.example`):

| Переменная | Назначение | По умолчанию |
|---|---|---|
| `HTTP_ADDR` | Адрес сервера | `:8080` |
| `DATABASE_URL` | Строка подключения к PostgreSQL | обязательна |
| `JWT_SECRET` | Ключ подписи токенов | обязательна |
| `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL` | Сроки токенов | `15m`, `168h` |
| `MIGRATE_ON_START`, `SEED_ON_START` | Применять миграции и демо-данные при старте | `true`, `false` |
| `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET` | Хранилище файлов | бакет `media` |
| `CORS_ORIGINS` | Разрешённые адреса фронта | `http://localhost:3000` |
| `LOG_LEVEL`, `LOG_FORMAT` | Уровень и формат логов | `info`, `text` |

Фронт (`frontend/.env.example`): `API_URL` - адрес бэкэнда,
`COOKIE_SECURE=true` - куки только по HTTPS.

## База данных и seed

Схема - миграции goose в `backend/migrations`, демо-данные - в
`backend/seed` со своей таблицей версий. В Docker оба применяются при старте
бэкэнда. Вручную, из `backend/`:

```bash
MIGRATE_ON_START=true SEED_ON_START=true make run
```

Демо-данные: две организации (студенческий клуб Step Up и турклуб Tau Trek),
события в прошлом и будущем, записи, очередь, явка, отметки. Люди и телефоны
вымышленные.

## Тесты

| Вид | Что проверяет | Команда |
|---|---|---|
| Юнит, бэкэнд | Сервисы на моках репозиториев: запись, очередь, поздняя отмена, отметки, явка, членство, вход; токены, middleware | `cd backend && go test ./...` |
| Интеграционные и API | Настоящий Postgres в Docker: регистрация, вход, refresh, права и роли, CRUD событий, запись, конкурентная запись 20 человек на 5 мест | `cd backend && make test-integration` |
| Юнит, фронт | Чистая логика фронта: очередь в интерфейсе, явка, отметки, телефоны, форматирование | `cd frontend && npm test` |
| E2E | Новичок регистрируется, выбирает организацию, заполняет анкету, записывается и отменяет запись; ошибка входа; поиск организаций | `cd frontend && npx playwright test` при запущенной системе |

Интеграционные тесты сами поднимают Postgres через testcontainers, нужен
запущенный Docker. Тест конкурентности проверен на способность падать: без
блокировки строки события на пять мест записывается десять человек.

Последний прогон: юнит-тесты бэкэнда и фронта (299) - зелёные,
интеграционные - зелёные, E2E - 3 из 3.

## Адрес

Проект разворачивается локально: http://localhost:3000 после
`docker compose up --build`.

## Тестовые аккаунты

Только для локального запуска, создаются seed-данными.

| Роль | Почта | Пароль |
|---|---|---|
| Админ платформы и админ Step Up | `admin@expedition.kz` | `Admin2026!` |
| Лидер Step Up | `leader@stepup.kz` | `Leader2026!` |
| Участник Step Up | `member@stepup.kz` | `Member2026!` |
| Гость без организации | `guest@example.kz` | `Guest2026!` |
| Админ турклуба Tau Trek | `tau@example.kz` | `Leader2026!` |

## Ограничения и что дальше

- Вход только по почте и паролю. В дипломной версии - Keycloak с входом
  через Google ([docs/BACKEND.md](docs/BACKEND.md)).
- Нет сброса пароля по почте: в локальной версии некуда отправлять письма.
- Официальные образы MinIO перестали публиковаться в конце 2025 года, в
  compose стоит сборка Bitnami.
- Текущая организация хранится в куке, а не в адресе страницы, поэтому
  ссылка на страницу клуба ведёт в ту организацию, которую человек выбрал.
- Экраны лидера только на русском, как было в Step Up.

## Вклад

Индивидуальный проект: проектирование, бэкэнд, перенос фронта, тесты и
документация - автор.
