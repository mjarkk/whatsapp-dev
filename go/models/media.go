package models

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"math/rand"
	"net/url"
	"strconv"
	"strings"
	"time"

	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/state"
	"gorm.io/gorm"
)

type Media struct {
	gorm.Model
	MetaID   string `json:"id" gorm:"uniqueIndex"`
	MimeType string `json:"mimeType"`
	Sha256   string `json:"sha256"`
	FileSize int64  `json:"fileSize"`
	Filename string `json:"filename"`
	Data     []byte `json:"-"`
}

func CreateMedia(data []byte, mimeType string, filename string) (*Media, error) {
	sum := sha256.Sum256(data)
	media := &Media{
		MetaID:   strconv.FormatInt(1e15+rand.Int63n(9e15), 10),
		MimeType: mimeType,
		Sha256:   base64.StdEncoding.EncodeToString(sum[:]),
		FileSize: int64(len(data)),
		Filename: filename,
		Data:     data,
	}
	return media, DB.Create(media).Error
}

func FindMedia(metaID string) (*Media, error) {
	media := Media{}
	err := DB.Where("meta_id = ?", metaID).Limit(1).Find(&media).Error
	if err != nil {
		return nil, err
	}
	if media.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &media, nil
}

// URLLifetime matches Meta: a media url "is only valid for 5 minutes".
// https://developers.facebook.com/documentation/business-messaging/whatsapp/business-phone-numbers/media#download-media
const URLLifetime = 5 * time.Minute

// URL mimics lookaside.fbsbx.com/whatsapp_business/attachments/?mid=…&ext=…&hash=… on whatsapp-dev's own host.
func (m *Media) URL(baseURL string) string {
	expires := strconv.FormatInt(time.Now().Add(URLLifetime).Unix(), 10)
	query := url.Values{"mid": {m.MetaID}, "ext": {expires}, "hash": {mediaURLHash(m.MetaID, expires)}}
	return strings.TrimSuffix(baseURL, "/") + "/whatsapp_business/attachments/?" + query.Encode()
}

func ValidMediaURL(mid, expires, hash string) bool {
	expiresUnix, err := strconv.ParseInt(expires, 10, 64)
	if err != nil || time.Now().Unix() > expiresUnix {
		return false
	}
	return hmac.Equal([]byte(hash), []byte(mediaURLHash(mid, expires)))
}

func mediaURLHash(mid, expires string) string {
	mac := hmac.New(sha256.New, []byte(state.AppSecret.Get()))
	mac.Write([]byte(mid + ":" + expires))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))[:22]
}
