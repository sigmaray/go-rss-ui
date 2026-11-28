describe('Feed Management', () => {
  before(() => {
    cy.clearAllTables()
    cy.seedUsers()
  })

  beforeEach(() => {
    cy.loginWithSession()
  })

  describe('Feed List', () => {
    it('should display feeds list page', () => {
      cy.visit('/admin/feeds')
      cy.get('h1').contains('Feed Management').should('be.visible')
      cy.get('a[href="/admin/feeds/new"]').should('be.visible').should('contain', 'Create New Feed')
      cy.get('table').should('be.visible')
      cy.get('table thead tr').should('contain', 'ID')
      cy.get('table thead tr').should('contain', 'URL')
      cy.get('table thead tr').should('contain', 'Title')
      cy.get('table thead tr').should('contain', 'Active?')
      cy.get('table thead tr').should('contain', 'Created At')
      cy.get('table thead tr').should('contain', 'Actions')
    })

    it('should have navigation links', () => {
      cy.visit('/admin/feeds')
      cy.get('a[href="/admin/users"]').should('be.visible')
      cy.get('a[href="/admin/items"]').should('be.visible')
    })
  })

  describe('Create Feed', () => {
    it('should display create feed form', () => {
      cy.visit('/admin/feeds')
      cy.get('a[href="/admin/feeds/new"]').first().click()
      cy.url().should('include', '/admin/feeds/new')
      cy.get('h1').contains('Create New Feed').should('be.visible')
      cy.get('input[name="url"]').should('be.visible')
      cy.get('input[name="active"]').should('be.checked')
      cy.get('input[name="check_interval_seconds"]').should('have.value', '')
      cy.contains('.form-text', 'Leave empty to use the global fetch interval from Settings.').should('be.visible')
      cy.get('form[action="/admin/feeds"] button[type="submit"]').should('be.visible').should('contain', 'Create Feed')
      cy.get('form[action="/admin/feeds"] a[href="/admin/feeds"]').should('be.visible').should('contain', 'Cancel')
    })

    it('should save inactive state and an optional check interval, then update both', () => {
      const feedUrl = `https://example.com/interval_${Date.now()}.xml`

      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(feedUrl)
      cy.get('input[name="active"]').uncheck()
      cy.get('input[name="check_interval_seconds"]').type('17')
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      cy.location('pathname').should('eq', '/admin/feeds')

      cy.contains('tbody tr', feedUrl).within(() => {
        cy.get('td').eq(3).should('contain', 'No')
      })
      cy.contains('tbody tr', feedUrl).find('td').first().invoke('text').then((id) => {
        cy.visit(`/admin/feeds/${id.trim()}`)
      })

      cy.contains('dt', 'Active?').next('dd').should('contain', 'No')
      cy.visit('/admin/feeds')
      cy.contains('tbody tr', feedUrl).find('a[href*="/edit"]').click()
      cy.get('input[name="active"]').should('not.be.checked')
      cy.get('input[name="check_interval_seconds"]').should('have.value', '17')

      cy.get('input[name="active"]').check()
      cy.get('input[name="check_interval_seconds"]').clear()
      cy.get('form[action*="/edit"] button[type="submit"]').click()
      cy.location('pathname').should('eq', '/admin/feeds')
      cy.contains('tbody tr', feedUrl).find('td').eq(3).should('contain', 'Yes')
      cy.contains('tbody tr', feedUrl).find('a[href*="/edit"]').click()
      cy.get('input[name="active"]').should('be.checked')
      cy.get('input[name="check_interval_seconds"]').should('have.value', '')
    })

    it('should not manually fetch an inactive feed', () => {
      const feedUrl = `${Cypress.config('baseUrl')}/test_feeds/error404.xml`

      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(feedUrl)
      cy.get('input[name="active"]').uncheck()
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      cy.location('pathname').should('eq', '/admin/feeds')

      cy.contains('tbody tr', 'error404.xml').find('form[action*="/fetch"] button').click()
      cy.get('.alert-danger').should('contain', 'feed is inactive')
      cy.contains('tbody tr', 'error404.xml').find('td').eq(5).should('contain', '—')
    })

    it('should create a new feed successfully', () => {
      cy.visit('/admin/feeds/new')
      const feedUrl = `https://example.com/rss_${Date.now()}.xml`
      cy.get('input[name="url"]').type(feedUrl)
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      
      cy.url().should('include', '/admin/feeds')
      cy.get('tbody tr').should('contain', feedUrl)
    })

    it('should show error when creating feed with empty URL', () => {
      cy.visit('/admin/feeds/new')
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      
      // Проверка HTML5 должна предотвратить отправку формы.
      cy.get('input[name="url"]:invalid').should('exist')
    })

    it('should show error when creating feed with duplicate URL', () => {
      const feedUrl = `https://example.com/duplicate_${Date.now()}.xml`
      
      // Создать первую ленту.
      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(feedUrl)
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      cy.url().should('include', '/admin/feeds')
      
      // Проверить, что лента создана.
      cy.get('tbody tr').filter(`:contains("${feedUrl}")`).should('have.length', 1)
      
      // Попытаться создать дубликат.
      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(feedUrl)
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      
      cy.get('h1').contains('Create New Feed').should('be.visible')
      cy.get('.alert-danger').should('be.visible').should('contain', 'Feed URL already exists')
      cy.visit('/admin/feeds')
      cy.get('tbody tr').filter(`:contains("${feedUrl}")`).should('have.length', 1)
    })

    it('should cancel create feed and return to feeds list', () => {
      cy.visit('/admin/feeds/new')
      cy.get('form[action="/admin/feeds"] a[href="/admin/feeds"]').first().click()
      cy.url().should('eq', Cypress.config('baseUrl') + '/admin/feeds')
      cy.get('h1').contains('Feed Management').should('be.visible')
    })
  })

  describe('Edit Feed', () => {
    let testFeedId
    let testFeedUrl

    beforeEach(() => {
      testFeedUrl = `https://example.com/edittest_${Date.now()}.xml`
      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(testFeedUrl)
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      cy.visit('/admin/feeds')
      cy.get('tbody tr').contains(testFeedUrl).parent('tr').find('td').first().then(($td) => {
        testFeedId = $td.text().trim()
      })
    })

    it('should display edit feed form', () => {
      cy.visit('/admin/feeds')
      cy.get('tbody tr').contains(testFeedUrl).parent('tr').find('a[href*="/edit"]').click()
      cy.url().should('include', `/admin/feeds/${testFeedId}/edit`)
      cy.get('h1').contains('Edit Feed').should('be.visible')
      cy.get('input[name="url"]').should('have.value', testFeedUrl)
      cy.get('form[action*="/edit"] button[type="submit"]').should('be.visible').should('contain', 'Update Feed')
      cy.get('form[action*="/edit"] a[href="/admin/feeds"]').should('be.visible').should('contain', 'Cancel')
    })

    it('should update feed URL successfully', () => {
      const newFeedUrl = `https://example.com/updated_${Date.now()}.xml`
      cy.visit(`/admin/feeds/${testFeedId}/edit`)
      cy.get('input[name="url"]').clear().type(newFeedUrl)
      cy.get('form[action*="/edit"] button[type="submit"]').click()

      cy.url().should('include', '/admin/feeds')
      cy.get('tbody tr').should('contain', newFeedUrl)
      cy.get('tbody tr').should('not.contain', testFeedUrl)
    })

    it('should show error when updating feed with duplicate URL', () => {
      const otherFeedUrl = `https://example.com/other_${Date.now()}.xml`
      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(otherFeedUrl)
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()

      cy.visit(`/admin/feeds/${testFeedId}/edit`)
      cy.get('input[name="url"]').clear().type(otherFeedUrl)
      cy.get('form[action*="/edit"] button[type="submit"]').click()

      cy.get('h1').contains('Edit Feed').should('be.visible')
      cy.get('.alert-danger').should('be.visible').should('contain', 'Feed URL already exists')
      cy.visit('/admin/feeds')
      cy.get('tbody tr').should('contain', testFeedUrl)
      cy.get('tbody tr').should('contain', otherFeedUrl)
    })

    it('should cancel edit and return to feeds list', () => {
      cy.visit(`/admin/feeds/${testFeedId}/edit`)
      cy.get('form[action*="/edit"] a[href="/admin/feeds"]').first().click()
      cy.url().should('eq', Cypress.config('baseUrl') + '/admin/feeds')
      cy.get('h1').contains('Feed Management').should('be.visible')
    })

    it('should show error when editing non-existent feed', () => {
      cy.visit('/admin/feeds/99999/edit', { failOnStatusCode: false })
      cy.url().should('include', '/admin/feeds')
      cy.get('.alert-danger').should('be.visible').should('contain', 'Feed not found')
    })
  })

  describe('Delete Feed', () => {
    let testFeedUrl

    beforeEach(() => {
      testFeedUrl = `https://example.com/deletetest_${Date.now()}.xml`
      cy.visit('/admin/feeds/new')
      cy.get('input[name="url"]').type(testFeedUrl)
      cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
      cy.visit('/admin/feeds')
      cy.get('tbody tr').contains(testFeedUrl).parent('tr').find('td').first().invoke('text').as('testFeedId')
    })

    it('should display feed detail page by id', () => {
      cy.get('@testFeedId').then((id) => {
        const feedId = id.trim()
        cy.visit(`/admin/feeds/${feedId}`)
        cy.url().should('include', `/admin/feeds/${feedId}`)
        cy.get('h2').contains('Feed Information').should('be.visible')
        cy.contains('dd', testFeedUrl).should('be.visible')
      })
    })

    it('should delete feed successfully', () => {
      cy.visit('/admin/feeds')
      cy.get('tbody tr').contains(testFeedUrl).should('exist')
      
      cy.stubConfirm(true)
      cy.get('tbody tr').contains(testFeedUrl).parent('tr').find('form[action*="/delete"] button').click()
      
      cy.url().should('include', '/admin/feeds')
      // Проверить, что ленты больше нет в таблице.
      // Если таблица пуста, в tbody может не быть элементов tr.
      cy.get('tbody').then(($tbody) => {
        if ($tbody.find('tr').length > 0) {
          // Если строки есть, проверить, что testFeedUrl отсутствует во всех них.
          cy.get('tbody tr').should('not.contain', testFeedUrl)
        } else {
          // Пустая таблица допустима: лента удалена.
          cy.get('tbody').should('exist')
        }
      })
    })

    it('should cancel delete when confirmation is rejected', () => {
      cy.visit('/admin/feeds')
      cy.get('tbody tr').contains(testFeedUrl).should('exist')
      
      cy.stubConfirm(false)
      cy.get('tbody tr').contains(testFeedUrl).parent('tr').find('form[action*="/delete"] button').click()
      
      // Лента должна сохраниться.
      cy.get('tbody tr').should('contain', testFeedUrl)
    })
  })

  describe('Delete All Feeds', () => {
    beforeEach(() => {
      // Создать несколько тестовых лент.
      const feedUrls = [
        `https://example123.com/deleteall1_${Date.now()}.xml`,
        `https://example123.com/deleteall2_${Date.now()}.xml`,
        `https://example123.com/deleteall3_${Date.now()}.xml`
      ]
      
      feedUrls.forEach((feedUrl) => {
        cy.visit('/admin/feeds/new')
        cy.get('input[name="url"]').type(feedUrl)
        cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
        cy.url().should('include', '/admin/feeds')
      })
    })

    it('should display Delete All Feeds button', () => {
      cy.visit('/admin/feeds')
      cy.get('form[action="/admin/feeds/delete-all"]').should('be.visible')
      cy.get('form[action="/admin/feeds/delete-all"] button').should('be.visible').should('contain', 'Delete All Feeds')
    })

    it('should delete all feeds when confirmed', () => {
      cy.visit('/admin/feeds')
      
      // Получить исходное число лент.
      cy.get('tbody tr').then(($rows) => {
        const initialCount = $rows.length
        expect(initialCount).to.be.at.least(3)
        
        cy.stubConfirm(true)
        cy.get('form[action="/admin/feeds/delete-all"] button').click()
        
        cy.url().should('include', '/admin/feeds')
        // Все ленты должны быть удалены.
        cy.get('tbody tr').should('have.length', 0)
      })
    })

    it('should not delete feeds when confirmation is rejected', () => {
      cy.visit('/admin/feeds')
      
      // Посчитать ленты до операции.
      cy.get('tbody tr').then(($rows) => {
        const initialCount = $rows.length
        expect(initialCount).to.be.at.least(3)
        
        cy.stubConfirm(false)
        cy.get('form[action="/admin/feeds/delete-all"] button').click()
        
        // Ленты должны сохраниться.
        cy.get('tbody tr').should('have.length', initialCount)
      })
    })
  })
})

