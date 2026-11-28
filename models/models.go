// Этот файл определяет модели базы данных для пользователей, лент, записей и настроек приложения.
package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User представляет учётную запись для входа в приложение.
type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;not null"`
	Password string
}

// BeforeSave — хук GORM для хеширования пароля перед сохранением.
// Получатель user — сохраняемая учётная запись, пароль которой может потребоваться захешировать.
// Параметры:
// tx — транзакция GORM для сохранения модели и хеша пароля.
func (user *User) BeforeSave(tx *gorm.DB) error {
	// Не хешировать пустой пароль.
	if len(user.Password) == 0 {
		return nil
	}

	// Проверить, является ли пароль уже хешем bcrypt.
	// Хеши bcrypt начинаются с $2a$, $2b$ или $2y$ и содержат 60 символов.
	isHashed := len(user.Password) == 60 &&
		len(user.Password) >= 4 &&
		user.Password[0] == '$' &&
		user.Password[1] == '2' &&
		(user.Password[2] == 'a' || user.Password[2] == 'b' || user.Password[2] == 'y') &&
		user.Password[3] == '$'

	// Хешировать, только если пароль ещё не захеширован.
	// Это предотвращает повторное хеширование при обновлении пользователя без смены пароля.
	if !isHashed {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.Password = string(hashedPassword)
	}
	return nil
}

// CheckPassword сравнивает пароль в открытом виде с хешем пароля пользователя.
// Получатель user — учётная запись, хеш сохранённого пароля которой проверяется.
// Параметры:
// password — пароль в открытом виде для сравнения с сохранённым хешем.
func (user *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}

// Feed представляет RSS- или Atom-ленту и её параметры загрузки.
type Feed struct {
	gorm.Model
	URL                       string `gorm:"uniqueIndex;not null"`
	Active                    bool   `gorm:"not null;default:true"`
	CheckIntervalSeconds      *int
	Title                     string
	Description               string
	LastSuccessfullyFetchedAt *time.Time
	LastError                 string `gorm:"type:text"`
	LastErrorAt               *time.Time
	Items                     []Item `gorm:"foreignKey:FeedID;constraint:OnDelete:CASCADE;"`
}

const MaxFeedCheckIntervalSeconds = 2_147_483_647

// Item представляет статью или запись, импортированную из ленты.
type Item struct {
	gorm.Model
	FeedID      uint `gorm:"not null;index"`
	Title       string
	Link        string
	Description string `gorm:"type:text"`
	Content     string `gorm:"type:text"`
	Author      string
	PublishedAt *time.Time
	GUID        string `gorm:"index"` // Unique identifier from feed
	Feed        Feed   `gorm:"foreignKey:FeedID"`
}

// AppSettings хранит именованную настройку приложения и её значение.
type AppSettings struct {
	ID                       uint `gorm:"primaryKey"`
	FeedFetchIntervalSeconds int  `gorm:"not null;default:60"`
	CreatedAt                time.Time
	UpdatedAt                time.Time
}
