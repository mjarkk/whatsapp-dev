package models

import . "github.com/mjarkk/whatsapp-dev/go/db"

func Migrate() error {
	return DB.AutoMigrate(
		&Conversation{},
		&Message{},
		&Template{},
		&TemplateCustomButton{},
		&MessageButton{},
		&Media{},
		&Account{},
		&AccessToken{},
	)
}
