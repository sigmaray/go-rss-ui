# Тесты Cypress для Go RSS UI

Сквозные тесты приложения Go RSS UI с использованием Cypress.

## Требования

1. Установленные Node.js и npm.
2. Доступная база PostgreSQL; рекомендуется отдельная тестовая база, например `go_rss_ui_test`.
3. Приложение Go запущено по адресу `http://localhost:8083` в режиме Cypress.

## Запуск приложения для тестов

Тесты используют маршруты `/tools/*` (очистка таблиц, создание пользователей и т. п.) и загружают данные из `/test_feeds/*`. Эти маршруты доступны только в режиме Cypress:

```bash
GO_RSS_UI_PORT=8083 GO_RSS_UI_DB_NAME=go_rss_ui_test GO_RSS_UI_CYPRESS=1 go run . server

# Либо с автоматической перезагрузкой:
GO_RSS_UI_CYPRESS=true GO_RSS_UI_PORT=8083 GO_RSS_UI_DB_NAME=go_rss_ui_test air
```

Для включения режима укажите `GO_RSS_UI_CYPRESS=1` или `GO_RSS_UI_CYPRESS=true` (также принимаются `yes` и `on`). Без этого режима маршруты `/tools/*` и `/test_feeds/*` не регистрируются, поэтому подготовка базы данных тестами завершится ошибкой.

## Установка

```bash
npm install
```

## Запуск тестов

Открыть интерактивный запускатель Cypress:

```bash
npm run cypress:open
```

Запустить все тесты без окна браузера:

```bash
npm run cypress:run
# псевдоним:
npm test
```

Запустить тесты с видимым окном браузера:

```bash
npm run cypress:run:headed
# псевдоним:
npm test:headed
```

## Состав тестов

| Спецификация | Проверки |
|---|---|
| `cypress/e2e/home.cy.js` | Главная страница, заголовок и отсутствие панели навигации без входа; база не нужна |
| `cypress/e2e/health.cy.js` | Проверки доступности (`HEAD /`, `GET` и `HEAD /health`); база не нужна |
| `cypress/e2e/auth.cy.js` | Вход, выход, перенаправления и неверные учётные данные |
| `cypress/e2e/admin.cy.js` | Панель администратора, таблица пользователей и кнопка выхода |
| `cypress/e2e/feeds.cy.js` | CRUD лент, активность, необязательный интервал, проверка данных и массовое удаление |
| `cypress/e2e/items.cy.js` | Список и подробности записей, пустое состояние и массовое удаление |
| `cypress/e2e/settings.cy.js` | Настройка интервала загрузки и примеры строк подключения на `/admin/info` |
| `cypress/e2e/user_management.cy.js` | CRUD пользователей, проверка данных и уникальности |
| `cypress/e2e/test_feeds.cy.js` | Загрузка тестовых лент, ссылки на записи и обработка ошибок |
| `cypress/e2e/tools.cy.js` | Отключение и включение всех лент через `/tools` |
| `cypress/e2e/integration.cy.js` | Полный сценарий входа и выхода, повтор после неудачного входа |
| `cypress/e2e/api.cy.js` | REST API `/api/v1`: авторизация, CRUD пользователей, лент и записей, загрузка и Swagger |

Большинство спецификаций сбрасывает базу один раз перед запуском файла в хуке `before()`:

```javascript
before(() => {
  cy.clearAllTables()
  cy.seedUsers()
})
```

Спецификации, которым нужна авторизованная сессия, также вызывают `cy.loginWithSession()` в `beforeEach()`.

## Пользовательские команды

Команды определены в `cypress/support/commands.js`:

| Команда | Назначение |
|---|---|
| `cy.clearAllTables()` | Очистить таблицы через `POST /tools/clear-all-tables` |
| `cy.seedUsers()` | Создать администратора через `POST /tools/seed-users` |
| `cy.clearTable(tableName)` | Очистить таблицу `users`, `feeds` или `items` через `POST /tools/clear-table` |
| `cy.loginWithSession(username, password)` | Войти с кэшированием `cy.session` в пределах файла тестов; по умолчанию `admin` / `password` |
| `cy.login(username, password)` | Войти без кэширования сессии; значения по умолчанию `admin` / `password` |
| `cy.logout()` | Выйти из текущей учётной записи |
| `cy.shouldBeLoggedIn()` | Проверить, что URL содержит `/admin` |
| `cy.shouldBeLoggedOut()` | Проверить, что открыт адрес главной страницы |
| `cy.stubConfirm(accept)` | Подменить диалог `window.confirm`; по умолчанию подтвердить |
| `cy.apiLogin(username, password)` | Войти через `POST /api/v1/auth/login` |
| `cy.apiLoginWithSession(username, password)` | Войти через API с кэшированием `cy.session` |
| `cy.apiLogout()` | Выйти через `POST /api/v1/auth/logout` |
| `cy.apiRequest(options)` | Отправить запрос к API; `url` может быть абсолютным (`/api/v1/...`) или относительным (`users`) |

Команды инструментов принимают ответы HTTP `200` или `302`, поскольку обработчики Go могут перенаправлять на `/tools`. Тест инструментов проверяет массовое изменение состояния лент. Тест настроек проверяет глобальный интервал опроса и примеры URL PostgreSQL и Redis на `/admin/info`.

## Тестовые данные

- Администратор: имя `admin`, пароль `password` (создаётся через `seed-users` или `cy.seedUsers()`).
- Базовый адрес приложения: `http://localhost:8083`; при необходимости задайте `CYPRESS_BASE_URL`.
- Приложение должно быть запущено с `GO_RSS_UI_CYPRESS=1`.

## Настройки

Параметры определены в `cypress.config.js`:

- базовый адрес: `http://localhost:8083`;
- размер окна: 1280×720;
- тайм-ауты: 10 секунд для команд и 15 секунд для запросов и ответов;
- повторные попытки: 2 при запуске и 0 в интерактивном режиме;
- запись видео выключена;
- снимки экрана при ошибках включены.

Файлы поддержки загружаются из `cypress/support/e2e.js`, который подключает `commands.js`.
