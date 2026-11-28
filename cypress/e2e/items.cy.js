describe('Items Management', () => {
  before(() => {
    cy.clearAllTables()
    cy.seedUsers()    
  })

  beforeEach(() => {
    cy.loginWithSession()
  })

  describe('Items List', () => {
    it('should display items list page', () => {
      cy.visit('/admin/items')
      cy.get('h1').contains('Items').should('be.visible')
      cy.get('table').should('be.visible')
      cy.get('table thead tr').should('contain', 'ID')
      cy.get('table thead tr').should('contain', 'Title')
      cy.get('table thead tr').should('contain', 'Feed')
      cy.get('table thead tr').should('contain', 'Author')
      cy.get('table thead tr').should('contain', 'Published At')
      cy.get('table thead tr').should('contain', 'Created At')
      cy.get('table thead tr').should('contain', 'Actions')
    })

    it('should have navigation links', () => {
      cy.visit('/admin/items')
      cy.get('a[href="/admin/users"]').should('be.visible')
      cy.get('a[href="/admin/feeds"]').should('be.visible')
    })

    it('should display empty state when no items exist', () => {
      cy.visit('/admin/items')
      cy.get('table').should('be.visible')
      cy.get('tbody tr').should('have.length', 0)
    })
  })

  describe('View Item', () => {
    it('should show error when viewing non-existent item', () => {
      cy.visit('/admin/items/99999', { failOnStatusCode: false })
      // URL должен остаться прежним (без перенаправления).
      cy.url().should('include', '/admin/items/99999')
      // Должен вернуться статус 404.
      cy.request({
        url: '/admin/items/99999',
        failOnStatusCode: false
      }).then((response) => {
        expect(response.status).to.eq(404)
      })
      // Должно отображаться сообщение об ошибке.
      cy.get('.alert-danger').should('be.visible').should('contain', 'Item not found')
    })

    it('should display item detail page when items exist', () => {
      // Сначала создать ленту и загрузить записи, чтобы они появились.
      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(Cypress.config('baseUrl') + '/test_feeds/test1.xml')
      cy.get('form[action="/admin/feeds"]').submit()
      cy.url().should('include', '/admin/feeds')
      
      // Загрузить записи из ленты.
      cy.visit('/admin/items')
      cy.get('form[action="/admin/items/fetch"] button').click()
      cy.url().should('include', '/admin/items')
      cy.get('.alert-success').should('be.visible').should('contain', 'Fetched items')
      
      // Теперь проверить, что запись можно открыть.
      cy.get('tbody tr').should('have.length.at.least', 1)
      cy.get('tbody tr').first().find('a[href*="/items/"]').invoke('attr', 'href').then((href) => {
        const itemId = href.split('/').pop()
        cy.visit(`/admin/items/${itemId}`)
        cy.get('h2').should('be.visible')
        cy.get('a[href="/admin/items"]').should('be.visible').should('contain', 'Back to Items')
      })
    })
  })

  describe('Items with Feeds', () => {
    it('should display feed information for items', () => {
      cy.visit('/admin/items')
      // Проверить, что таблица содержит столбец ленты.
      cy.get('table thead tr').should('contain', 'Feed')
      // Если записи есть, проверить содержимое столбца ленты.
      cy.get('body').then(($body) => {
        if ($body.find('tbody tr').length > 0) {
          cy.get('tbody tr').first().find('td').eq(2).should('exist') // Feed column
        }
      })
    })
  })

  describe('Delete All Items', () => {
    beforeEach(() => {
      // Создать ленту и загрузить записи для последующего удаления.
      const feedUrl = Cypress.config('baseUrl') + '/test_feeds/test1.xml'
      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(feedUrl)
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      cy.url().should('include', '/admin/feeds')
      
      // Загрузить записи из ленты.
      cy.visit('/admin/items')
      cy.get('form[action="/admin/items/fetch"] button').click()
      cy.url().should('include', '/admin/items')
      cy.get('.alert-success').should('be.visible').should('contain', 'Fetched items')
      cy.get('tbody tr').should('have.length.at.least', 1)
    })

    it('should display Delete All Items button', () => {
      cy.visit('/admin/items')
      cy.get('form[action="/admin/items/delete-all"]').should('be.visible')
      cy.get('form[action="/admin/items/delete-all"] button').should('be.visible').should('contain', 'Delete All Items')
    })

    it('should delete all items when confirmed', () => {
      cy.visit('/admin/items')
      
      // Проверить наличие записей.
      cy.get('tbody tr').then(($rows) => {
        const initialCount = $rows.length
        expect(initialCount).to.be.at.least(1)
        
        cy.stubConfirm(true)
        cy.get('form[action="/admin/items/delete-all"] button').click()
        
        cy.url().should('include', '/admin/items')
        // Все записи должны быть удалены.
        cy.get('tbody tr').should('have.length', 0)
      })
    })

    it('should not delete items when confirmation is rejected', () => {
      cy.visit('/admin/items')
      
      // Посчитать записи до операции.
      cy.get('tbody tr').then(($rows) => {
        const initialCount = $rows.length
        expect(initialCount).to.be.at.least(1)
        
        cy.stubConfirm(false)
        cy.get('form[action="/admin/items/delete-all"] button').click()
        
        // Записи должны сохраниться.
        cy.get('tbody tr').should('have.length', initialCount)
      })
    })
  })
})

