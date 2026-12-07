package models

import (
	"testing"

	. "github.com/mjarkk/whatsapp-dev/go/db"
	"gorm.io/gorm"
)

// The tables as whatsapp-dev created them before coexistence support.
type oldConversation struct {
	gorm.Model
	PhoneNumberId string
	PhoneNumber   string
}

func (oldConversation) TableName() string { return "conversations" }

type oldTemplate struct {
	gorm.Model
	Name   string
	Header *string
	Body   string
	Footer *string
}

func (oldTemplate) TableName() string { return "templates" }

type oldMessage struct {
	gorm.Model
	ConversationID uint
	WhatsappID     string
	Direction      Direction
	Message        string
	Timestamp      int64
	Payload        *string
}

func (oldMessage) TableName() string { return "messages" }

func TestMigrateKeepsExistingData(t *testing.T) {
	Connect("file:migrate?mode=memory&cache=shared")
	err := DB.AutoMigrate(&oldConversation{}, &oldTemplate{}, &oldMessage{})
	if err != nil {
		t.Fatal(err)
	}
	DB.Create(&oldConversation{PhoneNumberId: "31612345678", PhoneNumber: "31612345678"})
	DB.Create(&oldTemplate{Name: "hello_world", Body: "Hi"})
	DB.Create(&oldMessage{ConversationID: 1, WhatsappID: "wamid.1", Direction: DirectionOut, Message: "Hoi", Timestamp: 1700000000})

	err = Migrate()
	if err != nil {
		t.Fatal(err)
	}

	template := Template{}
	DB.First(&template)
	if template.Name != "hello_world" || template.Status != "APPROVED" || template.Category != "UTILITY" || template.Language != "" {
		t.Errorf("existing template after migrate: %+v", template)
	}

	conversation := Conversation{}
	DB.Preload("Messages").First(&conversation)
	if conversation.PhoneNumber != "31612345678" || len(conversation.Messages) != 1 || conversation.Messages[0].WebhookType() != MessageTypeText {
		t.Errorf("existing conversation after migrate: %+v", conversation)
	}
	if conversation.Name() != DefaultProfileName || conversation.UserID != "" {
		t.Errorf("profile defaults: %q %q", conversation.Name(), conversation.UserID)
	}
	err = conversation.EnsureUserID()
	if err != nil || conversation.UserID[:3] != "NL." {
		t.Errorf("EnsureUserID: %v %q", err, conversation.UserID)
	}
}
