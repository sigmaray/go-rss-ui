describe('Full Application Flow', () => {
  before(() => {
    cy.clearAllTables()
    cy.seedUsers()
  })

  it('should complete full user journey: admin -> login -> admin -> logout', () => {
    cy.visit('/admin')

    // Должно перенаправить на страницу входа.
    cy.url().should('include', '/login')
    cy.get('h1').contains('Login').should('be.visible')

    // Войти с учётными данными администратора.
    cy.get('input[name="username"]').type('admin')
    cy.get('input[name="password"]').type('password')
    cy.get('button[type="submit"]').click()

    // Должно перенаправить в панель администратора.
    cy.url().should('include', '/admin')
    cy.get('h1').contains('User Management').should('be.visible')

    // Проверить, что администратор есть в списке.
    cy.get('tbody tr').should('have.length.at.least', 1)
    cy.get('tbody tr').contains('td', 'admin')

    // Выйти.
    cy.get('form[action="/logout"] button[type="submit"]').click()

    // Должна снова открыться главная страница.
    cy.url().should('eq', Cypress.config('baseUrl') + '/')
    cy.contains('h1', 'RSS Feeds').should('be.visible')
    cy.get('nav.navbar').should('not.exist')
  })

  it('should handle failed login and retry successfully', () => {
    // Попытаться открыть панель администратора без входа.
    cy.visit('/admin')
    cy.url().should('include', '/login')

    // Проверить неверные учётные данные.
    cy.get('input[name="username"]').type('wrong')
    cy.get('input[name="password"]').type('wrong')
    cy.get('button[type="submit"]').click()
    cy.contains('Invalid credentials').should('be.visible')
    cy.url().should('include', '/login')

    // Проверить верные учётные данные.
    cy.get('input[name="username"]').clear().type('admin')
    cy.get('input[name="password"]').clear().type('password')
    cy.get('button[type="submit"]').click()

    // Вход должен пройти успешно.
    cy.url().should('include', '/admin')
    cy.get('h1').contains('User Management').should('be.visible')
  })
})
