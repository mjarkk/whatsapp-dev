package models

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/utils/phonenumber"
	"gorm.io/gorm"
)

type Conversation struct {
	gorm.Model
	PhoneNumberId string    `json:"phoneNumberId"`
	PhoneNumber   string    `json:"phoneNumber"`
	ProfileName   string    `json:"profileName"`
	UserID        string    `json:"userId"`
	FailOutgoing  bool      `json:"failOutgoing"`
	Messages      []Message `json:"messages"`
}

// DefaultProfileName is what conversations created before profile names existed are reported as.
const DefaultProfileName = "Jhon doe"

func (c *Conversation) Name() string {
	if c.ProfileName == "" {
		return DefaultProfileName
	}
	return c.ProfileName
}

// EnsureUserID gives conversations stored before business-scoped user ids existed one and saves it.
func (c *Conversation) EnsureUserID() error {
	if c.UserID != "" {
		return nil
	}
	c.UserID = NewUserID(c.PhoneNumber)
	return DB.Model(c).Update("user_id", c.UserID).Error
}

// NewUserID makes a business-scoped user id: the user's ISO 3166 alpha-2 country, a dot and digits.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/business-scoped-user-ids
func NewUserID(phoneNumber string) string {
	return fmt.Sprintf("%s.%d%019d", phonenumber.Country(phoneNumber), 1+rand.Intn(9), rand.Int63n(1e18))
}

// LastCustomerMessageAt is zero when the customer never wrote.
func (c *Conversation) LastCustomerMessageAt() (time.Time, error) {
	var ts *int64
	err := DB.Model(&Message{}).
		Where("conversation_id = ? AND direction = ?", c.ID, DirectionOut).
		Select("MAX(timestamp)").
		Scan(&ts).Error
	if err != nil || ts == nil {
		return time.Time{}, err
	}
	return time.Unix(*ts, 0), nil
}

// Age moves every message back in time so the customer's last message is hours old, which closes the
// 24 hour customer service window without waiting. It never moves messages forward.
func (c *Conversation) Age(hours int) error {
	if hours <= 0 {
		return errors.New("hours must be positive")
	}
	last, err := c.LastCustomerMessageAt()
	if err != nil {
		return err
	}
	if last.IsZero() {
		return errors.New("the customer never wrote in this conversation")
	}

	shift := last.Unix() - time.Now().Add(-time.Duration(hours)*time.Hour).Unix()
	if shift <= 0 {
		return nil
	}
	return DB.Model(&Message{}).
		Where("conversation_id = ?", c.ID).
		Update("timestamp", gorm.Expr("timestamp - ?", shift)).Error
}

type Message struct {
	gorm.Model
	ConversationID uint            `json:"conversationId"`
	WhatsappID     string          `json:"whatsappID"`
	Direction      Direction       `json:"direction"`
	Type           MessageType     `json:"type"`
	Source         MessageSource   `json:"source"`
	Status         string          `json:"status"`
	StatusError    *string         `json:"statusError"`
	HeaderMessage  *string         `json:"headerMessage"`
	Message        string          `json:"message"`
	FooterMessage  *string         `json:"footerMessage"`
	Timestamp      int64           `json:"timestamp"`
	Payload        *string         `json:"payload"`
	MediaID        *string         `json:"mediaId"`
	MediaLink      *string         `json:"mediaLink"`
	MimeType       *string         `json:"mimeType"`
	Filename       *string         `json:"filename"`
	Buttons        []MessageButton `json:"buttons"`
}

type MessageButton struct {
	gorm.Model
	ConversationID uint    `json:"conversationId"`
	MessageID      uint    `json:"messageId"`
	Text           string  `json:"text"`
	Payload        *string `json:"payload"`
}

// Reply is the message the customer sends by tapping the button.
func (b MessageButton) Reply() Message {
	return Message{Type: MessageTypeButton, Message: b.Text, Payload: b.Payload}
}

// Direction is seen from the customer's phone: "in" is a message the business sent to the customer.
type Direction string

const (
	DirectionIn  Direction = "in"
	DirectionOut Direction = "out"
)

// MessageType is empty for messages stored before types existed; those are text, or a button reply when Payload is set.
type MessageType string

const (
	MessageTypeText     MessageType = "text"
	MessageTypeImage    MessageType = "image"
	MessageTypeDocument MessageType = "document"
	MessageTypeTemplate MessageType = "template"
	MessageTypeButton   MessageType = "button"
)

func (m Message) WebhookType() MessageType {
	switch {
	case m.Type == "" && m.Payload != nil:
		return MessageTypeButton
	case m.Type == "":
		return MessageTypeText
	default:
		return m.Type
	}
}

func (m Message) IsMedia() bool {
	t := m.WebhookType()
	return t == MessageTypeImage || t == MessageTypeDocument
}

type MessageSource string

const (
	SourceAPI         MessageSource = ""
	SourceBusinessApp MessageSource = "business_app"
)

func FindConversationByNumber(number string) (*Conversation, error) {
	conversation := Conversation{}
	err := DB.Where("phone_number = ?", number).Limit(1).Find(&conversation).Error
	if err != nil {
		return nil, err
	}
	if conversation.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &conversation, nil
}

// FindOrCreateConversation sets profileName only on a conversation it creates.
func FindOrCreateConversation(number string, profileName string) (*Conversation, error) {
	conversation, err := FindConversationByNumber(number)
	if err == nil || !errors.Is(err, gorm.ErrRecordNotFound) {
		return conversation, err
	}

	conversation = &Conversation{
		PhoneNumberId: number,
		PhoneNumber:   number,
		ProfileName:   profileName,
		UserID:        NewUserID(number),
	}
	return conversation, DB.Create(conversation).Error
}

func DeleteConversation(id uint) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Where("conversation_id = ?", id).Delete(&MessageButton{}).Error
		if err != nil {
			return err
		}
		err = tx.Where("conversation_id = ?", id).Delete(&Message{}).Error
		if err != nil {
			return err
		}
		return tx.Delete(&Conversation{}, id).Error
	})
}

func (m *Message) CreateOrAppend(number string) error {
	conversation, err := FindOrCreateConversation(number, "")
	if err != nil {
		return err
	}

	m.ConversationID = conversation.ID
	for idx, button := range m.Buttons {
		button.ConversationID = conversation.ID
		m.Buttons[idx] = button
	}

	return DB.Create(m).Error
}
