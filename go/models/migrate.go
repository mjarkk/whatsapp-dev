package models

import (
	. "github.com/mjarkk/whatsapp-dev/go/db"
	"gorm.io/gorm"
)

var tables = []any{
	&Conversation{},
	&Message{},
	&Template{},
	&TemplateCustomButton{},
	&MessageButton{},
	&Media{},
	&Account{},
	&AccessToken{},
}

func Migrate() error {
	return DB.AutoMigrate(tables...)
}

// Reset empties every table, soft deleted rows included, and seeds the sample template again.
// Access tokens issued by Embedded Signup stop working.
func Reset() error {
	err := DB.Transaction(func(tx *gorm.DB) error {
		for _, table := range tables {
			err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Unscoped().Delete(table).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return SeedTemplates()
}
