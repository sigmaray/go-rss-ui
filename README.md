# Веб-приложение Go RSS UI

Веб-приложение для управления RSS-лентами на Go, Gin, GORM и PostgreSQL. Оно поддерживает вход пользователей, управление лентами, автоматическую загрузку записей и подробное журналирование.

## Возможности

- Главная страница с заголовком приложения и навигацией.
- Авторизация на основе сессий с автоматическими перенаправлениями.
- Управление пользователями: создание, изменение и удаление; проверка уникальности имени; хеширование паролей bcrypt; постраничный вывод.
- Управление RSS-лентами: добавление, просмотр, удаление, фоновая загрузка, отслеживание состояния и массовые операции.
- Управление записями: просмотр, постраничный вывод, создание и обновление, полный просмотр, ручная загрузка и массовое удаление.
- При удалении ленты связанные записи удаляются каскадно на уровне базы данных.
- Журналы загрузки лент и структурированные журналы хранятся в Redis; доступ к ним есть на страницах `/admin/feed-fetching-log` и `/admin/zerolog`.
- Фоновый обработчик периодически загружает ленты параллельно (до 10 обработчиков), обрабатывает ошибки и повторные попытки.

## Технологии

- Сервер: Go и Gin
- База данных: PostgreSQL и ORM GORM
- Авторизация: сессии Gin
- Шаблоны: HTML на стороне сервера
- Разбор RSS: библиотека gofeed
- Сквозные тесты: Cypress

## Требования

- Go 1.25 или новее
- PostgreSQL
- Node.js и npm для тестов

## Установка

### Docker Compose (рекомендуется)

1. Клонируйте репозиторий и перейдите в каталог проекта:

   ```bash
   git clone <repository-url>
   cd go-rss-ui
   ```

2. Запустите приложение, выбрав конфигурацию:

   ```bash
   # Локальная разработка со встроенными PostgreSQL и Redis
   docker compose -f docker-compose.with-infra.yml up -d
   # Production с общей внешней инфраструктурой PostgreSQL и Redis
   docker compose -f docker-compose.yml up -d
   ```

3. При запуске контейнера автоматически выполняются миграции (см. `docker-entrypoint.sh`). При необходимости создайте администратора:

   ```bash
   docker compose -f docker-compose.with-infra.yml exec app ./go-rss-ui users-seed
   ```

Приложение будет доступно по адресу `http://localhost:8082`. Чтобы остановить локальную конфигурацию или посмотреть журналы:

```bash
docker compose -f docker-compose.with-infra.yml down
docker compose -f docker-compose.with-infra.yml logs -f app
```

### Ручная установка

1. Клонируйте репозиторий и загрузите зависимости Go:

   ```bash
   git clone <repository-url>
   cd go-rss-ui
   go mod download
   ```

2. Настройте PostgreSQL через `GO_RSS_UI_DATABASE_URL` либо отдельные переменные `GO_RSS_UI_DB_*`. Также задайте секрет сессии:

   ```bash
   export GO_RSS_UI_DATABASE_URL="host=localhost user=youruser password=yourpass dbname=yourdb port=5432 sslmode=disable"
   export GO_RSS_UI_SESSION_SECRET="replace-with-a-long-random-secret-at-least-32-characters"
   ```

3. Выполните миграции, при необходимости создайте администратора и запустите сервер:

   ```bash
   go run . migrate
   go run . users-seed
   go run . server
   ```

Сервер по умолчанию слушает порт 8082.

### Сборка Docker-образа

```bash
docker build -t go-rss-ui:latest .
```

Для Docker Compose передавайте `GO_RSS_UI_SESSION_SECRET` из окружения или локального файла `.env`, не добавляя реальный production-секрет в репозиторий. На Ubuntu секрет можно создать командой `openssl rand -base64 48`. Файл `.env` не следует хранить в системе контроля версий; production-секрет храните на сервере или в менеджере секретов.

Чтобы запустить собранный образ вручную, передайте параметры подключения к PostgreSQL и секрет сессии:

```bash
docker run -d \
  --name go-rss-ui-app \
  -p 8082:8082 \
  -e GO_RSS_UI_DB_HOST=postgres \
  -e GO_RSS_UI_DB_USER=postgres \
  -e GO_RSS_UI_DB_PASSWORD=postgres \
  -e GO_RSS_UI_DB_NAME=go_rss_ui \
  -e GO_RSS_UI_DB_PORT=5432 \
  -e GO_RSS_UI_SESSION_SECRET=replace-with-a-long-random-secret-at-least-32-characters \
  go-rss-ui:latest
```

## Настройка

Параметры задаются переменными окружения с префиксом `GO_RSS_UI_` (их можно поместить в `.env`).

### База данных

- `GO_RSS_UI_DATABASE_URL` — строка подключения PostgreSQL; имеет приоритет над отдельными параметрами.
- `GO_RSS_UI_DB_HOST` — сервер (`localhost`).
- `GO_RSS_UI_DB_USER` — пользователь (`postgres`).
- `GO_RSS_UI_DB_PASSWORD` — пароль (`postgres`).
- `GO_RSS_UI_DB_NAME` — имя базы (`go_rss_ui`).
- `GO_RSS_UI_DB_PORT` — порт (`5432`).
- `GO_RSS_UI_DB_SSLMODE` — режим SSL (`disable`).
- `GO_RSS_UI_DB_TIMEZONE` — часовой пояс (`Asia/Shanghai`).

Вместо полной строки подключения можно задать отдельные параметры, например:

```bash
export GO_RSS_UI_DB_HOST=localhost
export GO_RSS_UI_DB_USER=youruser
export GO_RSS_UI_DB_PASSWORD=yourpass
export GO_RSS_UI_DB_NAME=yourdb
export GO_RSS_UI_DB_PORT=5432
export GO_RSS_UI_DB_SSLMODE=disable
export GO_RSS_UI_DB_TIMEZONE=Asia/Shanghai
```

### Redis

- `GO_RSS_UI_REDIS_URL` — полная строка подключения, например `redis://:password@localhost:6379/0`; имеет приоритет над отдельными параметрами.
- `GO_RSS_UI_REDIS_HOST` — сервер (`localhost`).
- `GO_RSS_UI_REDIS_PORT` — порт (`6379`).
- `GO_RSS_UI_REDIS_PASSWORD` — пароль (по умолчанию пустой).

### Сервер и сессии

- `GO_RSS_UI_PORT` — порт сервера (`8082`).
- `GO_RSS_UI_ENV` — имя окружения; для production задайте `production`.
- `GO_RSS_UI_SESSION_SECRET` — ключ подписи сессии; обязателен в production и должен содержать не менее 32 символов.
- `GO_RSS_UI_SESSION_SECURE` — явная настройка флага `Secure` cookie; если не задана, в production защищённые cookie включены автоматически.

### Фоновая загрузка и тесты

- `GO_RSS_UI_BACKGROUND_FETCH_ENABLED` — включение фоновой загрузки (по умолчанию включена).
- Интервал загрузки настраивается на `/admin/settings` (по умолчанию 60 секунд).
- `GO_RSS_UI_CYPRESS` — режим инструментов для Cypress (по умолчанию выключен).

## Учётные данные по умолчанию

Команда создания пользователей добавляет администратора `admin`. Пароль по умолчанию — `password` (в зависимости от команды может быть `admin`).

## Команды CLI

- `go run . server` или `go run . s` — запуск веб-сервера.
- `go run . migrate`, `migrate-status`, `migrate-down`, `automigrate` — миграции и их состояние.
- `go run . db-create`, `db-drop`, `db-dump-structure`, `drop-all-tables` — операции с базой и схемой.
- `go run . users-seed`, `users-create`, `users-clear` — управление пользователями.
- `go run . feeds-seed`, `feeds-fetch` — создание лент и их загрузка.
- `go run . execute-sql "SELECT * FROM feeds"` — выполнение SQL; без аргумента запрос вводится интерактивно до `;` или Ctrl+D.

Доступны также следующие команды:

- `go run . db-create` создаёт базу приложения, `db-drop` удаляет её.
- `go run . db-dump-structure` сохраняет схему в `structure.sql` (только схему), `drop-all-tables` удаляет все таблицы текущей базы.
- `go run . users-create` интерактивно создаёт пользователя и считывает данные из стандартного ввода; `users-clear` удаляет данные таблицы пользователей.
- `go run . feeds-fetch` загружает и обрабатывает все RSS-ленты, создавая и обновляя записи.
- `go run . automigrate` выполняет миграции так же, как `migrate` (Goose).

## Маршруты (интерфейс и REST API)

### Публичный интерфейс

- `GET /` — главная страница; `GET /feeds` — список лент.
- `GET /login`, `POST /login` — форма и обработчик входа; `POST /logout` — выход.
- `GET /health` и `HEAD /health` — проверка работоспособности.

### Интерфейс администратора (`/admin/*`)

Все страницы требуют авторизации.

- Пользователи: `GET /admin/users`, `/admin/users/new`, `/admin/users/:id/edit`; `POST /admin/users`, `/admin/users/:id/edit`, `/admin/users/:id/delete`.
- Ленты: `GET /admin/feeds`, `/admin/feeds/new`, `/admin/feeds/:id`, `/admin/feeds/:id/edit`; `POST /admin/feeds`, `/admin/feeds/:id/edit`, `/admin/feeds/:id/fetch`, `/admin/feeds/:id/delete`, `/admin/feeds/delete-all`, `/admin/feeds/seed`.
- Записи: `GET /admin/items`, `/admin/items/:id`; `POST /admin/items/fetch`, `/admin/items/delete-all`.
- Журналы и сведения: `GET /admin/feed-fetching-log`, `/admin/zerolog`, `/admin/charts`, `/admin/info`; `POST /admin/info/dump-db-structure`.

### Инструменты Cypress (только при `GO_RSS_UI_CYPRESS=true`)

- `GET /test_feeds/*filepath` — тестовые RSS-файлы из `./test_feeds`; `GET /tools` — страница инструментов.
- `POST /tools/clear-all-tables`, `/tools/clear-table`, `/tools/seed-users`, `/tools/seed-users-and-login`, `/tools/seed-feeds` — очистка и заполнение данных.
- `POST /tools/drop-db`, `/tools/drop-all-tables`, `/tools/create-db`, `/tools/automigrate`, `/tools/migrate`, `/tools/dump-db-structure`, `/tools/execute-sql` — операции с базой.

### REST API (`/api/v1`, авторизация cookie)

- `POST /api/v1/auth/login`, `/api/v1/auth/logout` — вход и выход.
- Для авторизованных запросов доступны следующие маршруты:
  - Пользователи: `GET` и `POST /api/v1/users`; `GET`, `PUT` и `DELETE /api/v1/users/:id`.
  - Ленты: `GET` и `POST /api/v1/feeds`; `GET`, `PUT` и `DELETE /api/v1/feeds/:id`; `POST /api/v1/feeds/:id/fetch`.
  - Записи: `GET /api/v1/items` и `GET /api/v1/items/:id`.
- Swagger UI: `GET /swagger/*any`.

## Модели базы данных

- **User**: `ID` — первичный ключ; `Username` — уникальное имя (ограничение задано и в базе данных); `Password` — пароль, захешированный bcrypt; `CreatedAt`, `UpdatedAt`, `DeletedAt` — временные метки.
- **Feed**: `ID` — первичный ключ; `URL` — уникальный адрес ленты; `Title` и `Description` — заголовок и описание; `LastSuccessfullyFetchedAt` — время последней успешной загрузки; `LastError` и `LastErrorAt` — последняя ошибка и время её возникновения; `Items` — связанные записи с каскадным удалением.
- **Item**: `ID` — первичный ключ; `FeedID` — внешний ключ на Feed с каскадным удалением; `Title`, `Link`, `Description`, `Content`, `Author`, `PublishedAt` — данные записи; `GUID` — уникальный идентификатор из ленты; `Feed` — связанная лента.

## Тестирование

### Сквозные тесты Cypress

Установите зависимости, запустите сервер тестов и выполните тесты:

```bash
npm install
GO_RSS_UI_PORT=8083 GO_RSS_UI_DB_NAME=go_rss_ui_test GO_RSS_UI_CYPRESS=1 go run . server
npm run cypress:open
npm run cypress:run
```

Тесты проверяют главную страницу, авторизацию (вход и выход), управление пользователями (создание, изменение, удаление и уникальность имени), управление лентами (создание, удаление и массовые операции), записи (просмотр, загрузку и удаление), журналы, обработку ошибок и полный пользовательский сценарий. Подробности приведены в [README Cypress](./cypress/README.md).

Проверки Cypress охватывают главную страницу, поток авторизации, управление пользователями и лентами, просмотр и загрузку записей, журналы, обработку ошибок, интеграционный сценарий и REST API.

## Пример `.env`

См. [`.env.example`](./.env.example) для актуальных имён переменных и значений по умолчанию. Используются параметры `GO_RSS_UI_*`, например `GO_RSS_UI_DB_HOST`, `GO_RSS_UI_DATABASE_URL`, `GO_RSS_UI_CYPRESS` и `GO_RSS_UI_PORT`.

## Структура проекта

- `api/` — REST API и Swagger.
- `app/` — журналирование и инициализация приложения.
- `commands/` — команды CLI.
- `config/`, `database/`, `database/migrations/` — настройки, подключение и миграции.
- `handlers/`, `models/`, `services/` — обработчики, модели GORM и бизнес-логика.
- `templates/`, `static/` — HTML-шаблоны и статические файлы.
- `cypress/` — сквозные тесты.
- `router.go`, `cli.go`, `main.go` — маршрутизация, диспетчеризация CLI и точка входа.

## Разработка

При добавлении возможностей обновляйте маршруты в `router.go`, шаблоны в `templates/`, модели при необходимости и соответствующие Cypress-тесты в `cypress/e2e/`.

Для миграций используется [goose](https://github.com/pressly/goose); файлы находятся в `database/migrations/`. Новому файлу назначайте следующий последовательный номер (например, `00002_add_column.sql`) и описывайте действия миграции в секциях `-- +goose Up` и `-- +goose Down`.

Пример содержимого файла миграции:

```sql
-- +goose Up
ALTER TABLE feeds ADD COLUMN example TEXT;

-- +goose Down
ALTER TABLE feeds DROP COLUMN example;
```

Ключевые решения реализации: каскадное удаление на уровне БД с ограничением GORM `constraint:OnDelete:CASCADE`, проверка уникальности имён на уровне приложения и базы данных, хранение журналов загрузки и статистики в Redis, настраиваемый пул параллельной фоновой загрузки и библиотека paginate для постраничного вывода пользователей, лент и записей.

## Скриншоты

<img width="1306" height="1074" alt="Скриншот приложения" src="https://github.com/user-attachments/assets/5166352d-f0f6-4524-b48b-c24babaaa4a4" />

<img width="1306" height="1074" alt="Скриншот приложения" src="https://github.com/user-attachments/assets/7a71ae73-a971-40fd-9161-2ea64b2d07c7" />

<img width="1306" height="1074" alt="Скриншот приложения" src="https://github.com/user-attachments/assets/3bcbf654-2c8e-428a-a5be-6589513fcaaa" />

<img width="1306" height="1130" alt="Скриншот приложения" src="https://github.com/user-attachments/assets/eb9bff67-512f-4867-8605-8ce3891a1eae" />

<img width="1306" height="1130" alt="Скриншот приложения" src="https://github.com/user-attachments/assets/cc29b8d6-cd7f-4526-8d9b-cf9c35bc4eb2" />

## Лицензия

Проект распространяется с открытым исходным кодом по лицензии MIT.
