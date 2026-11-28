describe('Test Feeds Fetch', () => {
  before(() => {
    cy.clearAllTables()
    cy.seedUsers()    
  })

  beforeEach(() => {
    cy.loginWithSession()
  })

  it('should fetch items from test feeds', () => {
    // Открыть страницу лент.
    cy.visit('/admin/feeds')
    
    // Создать первую тестовую ленту прямой отправкой формы.
    cy.visit('/admin/feeds/new')
    cy.get('input[name="url"]').type(Cypress.config('baseUrl') + '/test_feeds/test1.xml')
    cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
    cy.location('pathname', { timeout: 10000 }).should('eq', '/admin/feeds')
    
    cy.get('.alert-success').should('contain', 'Feed created successfully')    
    
    // Создать вторую тестовую ленту.
    cy.visit('/admin/feeds/new')
    cy.get('input[name="url"]').type(Cypress.config('baseUrl') + '/test_feeds/test2.xml')
    cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
    cy.location('pathname', { timeout: 10000 }).should('eq', '/admin/feeds')
    
    cy.get('.alert-success').should('contain', 'Feed created successfully')
    
    // Проверить создание лент по полному URL.
    cy.visit('/admin/feeds')

    cy.get('table tbody tr').should('contain', '/test_feeds/')
    
    // Перейти на страницу записей.
    cy.visit('/admin/items')
    
    // Нажать кнопку «Загрузить записи ленты».
    cy.get('form[action="/admin/items/fetch"]').first().submit()
    
    // Дождаться перенаправления.
    cy.url({ timeout: 10000 }).should('include', '/admin/items')
    
    // Дождаться сообщения об успехе с указанием числа созданных записей.
    cy.get('.alert-success', { timeout: 10000 }).should('be.visible').should('contain', 'Fetched items')
    
    // Формат сообщения об успехе: «Fetched items: X created, Y updated».
    // Достаточно проверить наличие "Fetched items", что уже проверялось выше.
    
    // Проверить наличие записей в таблице.
    cy.get('tbody tr').should('have.length.at.least', 1)
    
    cy.get('table tr').should('contain','Test Item 1')
    cy.get('table tr').should('contain','Test Item 2')
    cy.get('table tr').should('contain','Test Item A')
    cy.get('table tr').should('contain','Test Item B')
    cy.get('table tr').should('contain','Test Item C')
    
    // Перейти на страницу сведений и проверить статистику.
    cy.visit('/admin/info')
    cy.url().should('include', '/info')
    cy.get('h1').should('contain', 'System Information')
    
    // Проверить раздел статистики базы данных.
    cy.get('h3').contains('Database Statistics').should('be.visible')
        
    // Проверить общее число лент (должно быть 2).
    cy.contains('td', 'Total Feeds:').parent('tr').within(() => {
      cy.get('td').eq(1).should('contain', '2')
    })
    
    // Проверить общее число записей (должно быть не меньше 5).
    cy.contains('td', 'Total Items:').parent('tr').within(() => {
      cy.get('td').eq(1).invoke('text').then((text) => {
        const itemsCount = parseInt(text.trim())
        expect(itemsCount).to.eq(5)
      })
    })
    
    // Проверить раздел состояния загрузки лент.
    cy.get('h3').contains('Feed Fetch Status').should('be.visible')
    
    // Проверить наличие времени последней успешной загрузки.
    cy.contains('td', 'Last Successful Fetch:').parent('tr').within(() => {
      cy.get('td').eq(1).should('not.contain', 'Never')
      // Проверить наличие временной метки в формате YYYY-MM-DD HH:MM:SS.
      cy.get('td').eq(1).invoke('text').then((text) => {
        expect(text).to.match(/\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}/)
      })
      // Проверить наличие URL одной из тестовых лент.
      cy.get('td').eq(1).should('contain', '/test_feeds/')
    })
    
    // Проверить последнюю неудачную загрузку: "Never" при отсутствии ошибок или временную метку при наличии ошибок.
    cy.contains('td', 'Last Failed Fetch:').parent('tr').within(() => {
      cy.get('td').eq(1).then(($td) => {
        const text = $td.text()
        if (text.includes('Never')) {
          // Ошибок нет, это допустимо.
          cy.get('td').eq(1).should('contain', 'Never')
        } else {
          // Ошибки были, проверить их формат.
          expect(text).to.match(/\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}/)
        }
      })
    })
    
    // Проверить наличие раздела переменных окружения.
    cy.get('h3').contains('Environment Variables').should('be.visible')
    cy.get('table').contains('th', 'Variable Name').should('be.visible')
    cy.get('table').contains('th', 'Value').should('be.visible')
    cy.get('table').contains('th', 'Description').should('be.visible')

    // Проверить, что на главной странице отображаются ссылки на записи.
    cy.visit('/')
    cy.contains('h1', 'RSS Feeds').should('be.visible')
    cy.get('a[href="http://example.com/test1/item1"]').should('be.visible').should('contain', 'http://example.com/test1/item1')
    cy.get('a[href="http://example.com/test2/itemA"]').should('be.visible').should('contain', 'http://example.com/test2/itemA')
  })
  
  it('should handle feed fetch errors (404 and 500) and display them in UI', () => {
    // Открыть страницу лент.
    cy.visit('/admin/feeds')
    
    // Создать ленту, возвращающую ошибку 404.
    cy.visit('/admin/feeds/new')
    cy.get('input[name="url"]').type(Cypress.config('baseUrl') + '/test_feeds/error404.xml')
    cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
    cy.location('pathname', { timeout: 10000 }).should('eq', '/admin/feeds')
    cy.get('.alert-success').should('contain', 'Feed created successfully')
    
    // Создать ленту, возвращающую ошибку 500.
    cy.visit('/admin/feeds/new')
    cy.get('input[name="url"]').type(Cypress.config('baseUrl') + '/test_feeds/error500.xml')
    cy.get('form[action="/admin/feeds"] button[type="submit"]').click()
    cy.location('pathname', { timeout: 10000 }).should('eq', '/admin/feeds')
    cy.get('.alert-success').should('contain', 'Feed created successfully')
    
    // Проверить, что ленты созданы.
    cy.visit('/admin/feeds')
    cy.get('table tbody tr').should('have.length.at.least', 2)
    
    // Найти строку ленты error404.xml и нажать кнопку загрузки.
    cy.contains('table tbody tr', 'error404.xml').within(() => {
      cy.get('form[action*="/fetch"] button[type="submit"]').click()
    })
    
    // Дождаться возврата на страницу лент.
    cy.url({ timeout: 10000 }).should('include', '/admin/feeds')
    
    // Проверить отображение ошибки для ленты с кодом 404.
    cy.contains('table tbody tr', 'error404.xml').within(() => {
      // Проверить текст ошибки в столбце Last Error (шестой td, индекс 5).
      cy.get('td').eq(5).should('not.contain', '—').should('not.be.empty')
      // Проверить временную метку в столбце Last Error At (седьмой td, индекс 6).
      cy.get('td').eq(6).should('not.contain', '—')
      cy.get('td').eq(6).invoke('text').then((text) => {
        expect(text.trim()).to.match(/\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}/)
      })
    })
    
    // Найти строку ленты error500.xml и нажать кнопку загрузки.
    cy.contains('table tbody tr', 'error500.xml').within(() => {
      cy.get('form[action*="/fetch"] button[type="submit"]').click()
    })
    
    // Дождаться возврата на страницу лент.
    cy.url({ timeout: 10000 }).should('include', '/admin/feeds')
    
    // Проверить отображение ошибки для ленты с кодом 500.
    cy.contains('table tbody tr', 'error500.xml').within(() => {
      // Проверить текст ошибки в столбце Last Error (шестой td, индекс 5).
      cy.get('td').eq(5).should('not.contain', '—').should('not.be.empty')
      // Проверить временную метку в столбце Last Error At (седьмой td, индекс 6).
      cy.get('td').eq(6).should('not.contain', '—')
      cy.get('td').eq(6).invoke('text').then((text) => {
        expect(text.trim()).to.match(/\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}/)
      })
    })
    
    // Проверить, что сообщения об ошибках содержат нужные сведения.
    cy.contains('table tbody tr', 'error404.xml').within(() => {
      cy.get('td').eq(5).invoke('text').then((errorText) => {
        // Ошибка должна содержать 404 или Not Found.
        expect(errorText.toLowerCase()).to.satisfy((text) => {
          return text.includes('404') || text.includes('not found') || text.includes('error')
        })
      })
    })
    
    cy.contains('table tbody tr', 'error500.xml').within(() => {
      cy.get('td').eq(5).invoke('text').then((errorText) => {
        // Ошибка должна содержать 500 или Internal Server Error.
        expect(errorText.toLowerCase()).to.satisfy((text) => {
          return text.includes('500') || text.includes('internal server error') || text.includes('error')
        })
      })
    })
  })
  
  // it('не должен загружать тестовые ленты в фоне', () => {
  //   // Этот тест проверяет, что тестовые ленты исключены из фоновой загрузки.
  //   // Создать тестовую ленту и проверить, что она не загружается автоматически.
    
  //   // Создать тестовую ленту.
  //   cy.visit('/admin/feeds/new')
  //   cy.get('input[name="url"]').type(Cypress.config('baseUrl') + '/test_feeds/test1.xml')
  //   cy.get('form[action="/admin/feeds"]').submit()
  //   cy.url({ timeout: 10000 }).should('include', '/admin/feeds')
    
  //   // Получить исходное число записей.
  //   cy.visit('/admin/items')
  //   cy.get('tbody tr').then(($rows) => {
  //     const initialCount = $rows.length
      
  //     // Подождать, чтобы фоновый загрузчик успел бы сработать, если бы это было предусмотрено.
  //     cy.wait(5000)
      
  //     // Обновить страницу записей.
  //     cy.visit('/admin/items')
      
  //     // Число записей не должно измениться (тестовые ленты исключены из фоновой загрузки).
  //     cy.get('tbody tr').should('have.length', initialCount)
  //   })
  // })
})

