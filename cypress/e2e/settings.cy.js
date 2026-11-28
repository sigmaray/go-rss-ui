describe('Application Settings', () => {
  before(() => {
    cy.clearAllTables()
    cy.seedUsers()
    cy.login()
    cy.visit('/admin/settings')
    cy.get('input[name="feed_fetch_interval_seconds"]').clear().type('60')
    cy.get('form[action="/admin/settings"] button[type="submit"]').click()
    cy.location('pathname').should('eq', '/admin/settings')
  })

  beforeEach(() => {
    cy.loginWithSession()
  })

  after(() => {
    cy.visit('/admin/settings')
    cy.get('input[name="feed_fetch_interval_seconds"]').clear().type('60')
    cy.get('form[action="/admin/settings"] button[type="submit"]').click()
  })

  it('shows the global feed fetch interval and lets an administrator save it', () => {
    cy.visit('/admin/settings')
    cy.get('h1').should('contain', 'Settings')
    cy.get('nav a[href="/admin/settings"]').should('have.class', 'active')
    cy.get('label[for="feed_fetch_interval_seconds"]').should('contain', 'Feed fetch interval (seconds)')
    cy.get('input[name="feed_fetch_interval_seconds"]')
      .should('have.attr', 'min', '1')
      .and('have.value', '60')
    cy.contains('.form-text', 'The default is 60 seconds.').should('be.visible')

    cy.get('input[name="feed_fetch_interval_seconds"]').clear().type('120')
    cy.get('form[action="/admin/settings"] button[type="submit"]').click()
    cy.location('pathname').should('eq', '/admin/settings')
    cy.get('.alert-success').should('contain', 'Settings saved successfully')
    cy.get('input[name="feed_fetch_interval_seconds"]').should('have.value', '120')
  })

  it('requires the global feed fetch interval to be positive', () => {
    cy.visit('/admin/settings')
    cy.get('input[name="feed_fetch_interval_seconds"]').clear().type('0')
    cy.get('input[name="feed_fetch_interval_seconds"]:invalid').should('exist')
  })

  it('documents complete PostgreSQL and Redis connection string examples', () => {
    cy.visit('/admin/info')
    cy.contains('tbody tr', 'GO_RSS_UI_DATABASE_URL').within(() => {
      cy.get('td').eq(2).should('contain', 'host=localhost user=postgres password=secret dbname=go_rss_ui')
    })
    cy.contains('tbody tr', 'GO_RSS_UI_REDIS_URL').within(() => {
      cy.get('td').eq(2)
        .should('contain', 'takes precedence over individual GO_RSS_UI_REDIS_* variables')
        .and('contain', 'redis://:secret@localhost:6379/0')
    })
  })
})
