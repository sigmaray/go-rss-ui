// ***********************************************
// В примере commands.js показано, как
// создавать пользовательские команды и переопределять
// существующие команды.
//
// Более подробные примеры пользовательских
// команд доступны здесь:
// https://on.cypress.io/custom-commands
// ***********************************************


// Создать пользователя admin через конечную точку тестовых инструментов.
Cypress.Commands.add('seedUsers', () => {
  cy.request({
    method: 'POST',
    url: '/tools/seed-users',
    followRedirect: false,
    failOnStatusCode: false
  }).then((response) => {
    expect([200, 302]).to.include(response.status)
  })
})

// Очистить все таблицы через конечную точку тестовых инструментов.
Cypress.Commands.add('clearAllTables', () => {
  cy.request({
    method: 'POST',
    url: '/tools/clear-all-tables',
    followRedirect: false,
    failOnStatusCode: false
  }).then((response) => {
    expect([200, 302]).to.include(response.status)
  })
})

Cypress.Commands.add('clearTable', (tableName) => {
  cy.request({
    method: 'POST',
    url: '/tools/clear-table',
    body: 'name=' + tableName,
    headers: {
      'Content-Type': 'application/x-www-form-urlencoded'
    },
    followRedirect: false,
    failOnStatusCode: false
  }).then((response) => {
    expect([200, 302]).to.include(response.status)
  })
})

// Вход через cy.session: сессия кэшируется только в текущем файле тестов.
Cypress.Commands.add('loginWithSession', (username = 'admin', password = 'password') => {
  cy.session([Cypress.spec.relative, username, password], () => {
    cy.visit('/login')
    cy.get('input[name="username"]').should('be.visible').type(username)
    cy.get('input[name="password"]').should('be.visible').type(password)
    cy.get('button[type="submit"]').should('be.visible').click()
    cy.url({ timeout: 10000 }).should('include', '/admin/users')
    cy.get('nav.navbar').should('be.visible')
  }, {
    cacheAcrossSpecs: false,
    validate() {
      cy.request({
        url: '/admin/users',
        followRedirect: false,
        failOnStatusCode: false,
      }).its('status').should('eq', 200)
    },
  })

  cy.visit('/admin/users')
  cy.url().should('include', '/admin')
})

// Пользовательская команда для входа.
Cypress.Commands.add('login', (username = 'admin', password = 'password') => {
  cy.visit('/login')
  cy.get('input[name="username"]').type(username)
  cy.get('input[name="password"]').type(password)
  cy.get('button[type="submit"]').click()
  cy.url().should('include', '/admin/users')
})

// Пользовательская команда для выхода.
Cypress.Commands.add('logout', () => {
  cy.get('form[action="/logout"] button[type="submit"]').click()
  cy.url().should('eq', Cypress.config('baseUrl') + '/')
})

// Пользовательская команда для проверки входа пользователя.
Cypress.Commands.add('shouldBeLoggedIn', () => {
  cy.url().should('include', '/admin')
})

// Пользовательская команда для проверки выхода пользователя.
Cypress.Commands.add('shouldBeLoggedOut', () => {
  cy.url().should('eq', Cypress.config('baseUrl') + '/')
})

// Автоматически подтверждать или отклонять window.confirm (событие Cypress window:confirm).
Cypress.Commands.add('stubConfirm', (accept = true) => {
  cy.on('window:confirm', () => accept)
})

// --- Команды REST API ---

Cypress.Commands.add('apiLogin', (username = 'admin', password = 'password') => {
  return cy.request({
    method: 'POST',
    url: '/api/v1/auth/login',
    body: { username, password },
  }).then((response) => {
    expect(response.status).to.eq(200)
    expect(response.body).to.have.property('username', username)
    return response
  })
})

Cypress.Commands.add('apiLoginWithSession', (username = 'admin', password = 'password') => {
  cy.session(['api', Cypress.spec.relative, username, password], () => {
    cy.apiLogin(username, password)
  }, {
    cacheAcrossSpecs: false,
    validate() {
      cy.request({
        url: '/api/v1/users',
        failOnStatusCode: false,
      }).its('status').should('eq', 200)
    },
  })
})

Cypress.Commands.add('apiLogout', () => {
  return cy.request({
    method: 'POST',
    url: '/api/v1/auth/logout',
  }).then((response) => {
    expect(response.status).to.eq(200)
    return response
  })
})

Cypress.Commands.add('apiRequest', (options) => {
  const url = options.url.startsWith('/') ? options.url : `/api/v1/${options.url}`
  return cy.request({
    failOnStatusCode: options.failOnStatusCode !== false,
    ...options,
    url,
  })
})
