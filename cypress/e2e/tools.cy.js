describe('Tools: bulk feed status', () => {
  before(() => {
    cy.clearAllTables()
    cy.seedUsers()
  })

  beforeEach(() => {
    cy.loginWithSession()
  })

  it('shows actions to disable and enable all feeds', () => {
    cy.visit('/tools')
    cy.get('form[action="/tools/feeds/disable-all"] button')
      .should('be.visible')
      .and('contain', 'Disable all feeds (set inactive)')
    cy.get('form[action="/tools/feeds/enable-all"] button')
      .should('be.visible')
      .and('contain', 'Enable all feeds (set active)')
  })

  it('disables and re-enables every feed', () => {
    const feedUrls = [
      `https://example.com/bulk-active-a-${Date.now()}.xml`,
      `https://example.com/bulk-active-b-${Date.now()}.xml`,
    ]

    feedUrls.forEach((feedUrl) => {
      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(feedUrl)
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      cy.location('pathname').should('eq', '/admin/feeds')
    })

    cy.visit('/tools')
    cy.stubConfirm(true)
    cy.get('form[action="/tools/feeds/disable-all"] button').click()
    cy.location('pathname').should('eq', '/tools')
    cy.get('.alert-success').should('contain', 'Set 2 feed(s) inactive')

    cy.visit('/admin/feeds')
    feedUrls.forEach((feedUrl) => {
      cy.contains('tbody tr', feedUrl).find('td').eq(3).should('contain', 'No')
    })

    cy.visit('/tools')
    cy.get('form[action="/tools/feeds/enable-all"] button').click()
    cy.location('pathname').should('eq', '/tools')
    cy.get('.alert-success').should('contain', 'Set 2 feed(s) active')

    cy.visit('/admin/feeds')
    feedUrls.forEach((feedUrl) => {
      cy.contains('tbody tr', feedUrl).find('td').eq(3).should('contain', 'Yes')
    })
  })
})
