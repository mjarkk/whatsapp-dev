package models

import (
	"time"

	. "github.com/mjarkk/whatsapp-dev/go/db"
	"gorm.io/gorm"
)

// Account is the single coexistence onboarding of the mocked number to the mocked app.
type Account struct {
	gorm.Model
	OnboardedAt        *time.Time `json:"onboardedAt"`
	DisconnectedAt     *time.Time `json:"disconnectedAt"`
	SubscribedAt       *time.Time `json:"subscribedAt"`
	ShareHistory       bool       `json:"shareHistory"`
	HistorySyncedAt    *time.Time `json:"historySyncedAt"`
	StateSyncedAt      *time.Time `json:"stateSyncedAt"`
	DisconnectedReason string     `json:"disconnectedReason"`
	// DisconnectedEvent is the account_update event the app got: PARTNER_REMOVED or ACCOUNT_OFFBOARDED.
	// Empty on accounts disconnected before it existed, which were all PARTNER_REMOVED.
	DisconnectedEvent string `json:"disconnectedEvent"`
}

func (a *Account) Disconnected() bool {
	return a.DisconnectedAt != nil
}

func GetAccount() (*Account, error) {
	account := Account{}
	err := DB.FirstOrCreate(&account, Account{Model: gorm.Model{ID: 1}}).Error
	return &account, err
}

func (a *Account) Save() error {
	return DB.Save(a).Error
}

type AccessToken struct {
	gorm.Model
	Token     string `gorm:"uniqueIndex"`
	RevokedAt *time.Time
}

// FindAccessToken returns nil when the token was never issued.
func FindAccessToken(token string) (*AccessToken, error) {
	accessToken := AccessToken{}
	err := DB.Where("token = ?", token).Limit(1).Find(&accessToken).Error
	if err != nil || accessToken.ID == 0 {
		return nil, err
	}
	return &accessToken, nil
}

func RevokeAccessTokens() error {
	return DB.Model(&AccessToken{}).Where("revoked_at IS NULL").Update("revoked_at", time.Now()).Error
}
