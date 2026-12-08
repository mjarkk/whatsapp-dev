package webhook

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

type DeliveryStatus string

const (
	DeliveryHeld      DeliveryStatus = "held"
	DeliverySending   DeliveryStatus = "sending"
	DeliveryDelivered DeliveryStatus = "delivered"
	DeliveryFailed    DeliveryStatus = "failed"
)

// Delivery is one webhook as the app received it, or failed to.
type Delivery struct {
	ID    uint64 `json:"id"`
	Time  int64  `json:"time"`
	Field string `json:"field"`
	// Kind is the field plus what happened, e.g. "messages · text" or "statuses · read".
	Kind string `json:"kind"`
	// PhoneNumber is the customer the webhook is about, empty for account wide webhooks.
	PhoneNumber string          `json:"phoneNumber"`
	Status      DeliveryStatus  `json:"status"`
	StatusCode  int             `json:"statusCode"`
	Error       string          `json:"error"`
	Payload     json.RawMessage `json:"payload"`
}

// Only the newest deliveries are kept, in memory: the log is for watching, not auditing.
const maxDeliveries = 500

var (
	deliveriesLock sync.Mutex
	deliveries     []Delivery
	lastDeliveryID uint64
)

// Deliveries returns the kept deliveries, oldest first.
func Deliveries() []Delivery {
	deliveriesLock.Lock()
	defer deliveriesLock.Unlock()
	// Not nil: an empty log must encode as [] for the UI.
	return append([]Delivery{}, deliveries...)
}

func broadcastDelivery(d Delivery) {
	websocket.SendJSON(M{"type": "webhook", "webhook": d})
}

func recordDelivery(field string, value M, payload []byte, status DeliveryStatus) uint64 {
	deliveriesLock.Lock()
	lastDeliveryID++
	d := Delivery{
		ID:          lastDeliveryID,
		Time:        time.Now().Unix(),
		Field:       field,
		Kind:        deliveryKind(field, value),
		PhoneNumber: customerNumber(value),
		Status:      status,
		Payload:     payload,
	}
	deliveries = append(deliveries, d)
	if len(deliveries) > maxDeliveries {
		deliveries = deliveries[len(deliveries)-maxDeliveries:]
	}
	deliveriesLock.Unlock()

	broadcastDelivery(d)
	return d.ID
}

func updateDelivery(id uint64, status DeliveryStatus, err error) {
	deliveriesLock.Lock()
	idx := -1
	for i := len(deliveries) - 1; i >= 0; i-- {
		if deliveries[i].ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		deliveriesLock.Unlock()
		return
	}
	d := &deliveries[idx]
	d.Status = status
	d.Error = ""
	d.StatusCode = 0
	if err != nil {
		d.Error = err.Error()
		var respErr *ResponseError
		if errors.As(err, &respErr) {
			d.StatusCode = respErr.StatusCode
		}
	}
	updated := *d
	deliveriesLock.Unlock()

	broadcastDelivery(updated)
}

// finishDelivery must be called with what Deliver returned for the delivery.
func finishDelivery(id uint64, err error) {
	if err != nil {
		updateDelivery(id, DeliveryFailed, err)
		logDeliveryErr(err)
		return
	}
	updateDelivery(id, DeliveryDelivered, nil)
}

var customerKeys = map[string]string{"messages": "from", "statuses": "recipient_id", "message_echoes": "to"}

func firstItem(value M) (string, M) {
	for key := range customerKeys {
		if items, ok := value[key].([]M); ok && len(items) > 0 {
			return key, items[0]
		}
	}
	return "", nil
}

func customerNumber(value M) string {
	key, item := firstItem(value)
	if item == nil {
		return ""
	}
	number, _ := item[customerKeys[key]].(string)
	if number == state.PhoneNumber.Get() {
		return ""
	}
	return number
}

func deliveryKind(field string, value M) string {
	key, item := firstItem(value)
	if item == nil {
		return field
	}
	detailKey := "type"
	if key == "statuses" {
		detailKey = "status"
	}
	detail, ok := item[detailKey]
	if !ok {
		return field
	}
	return fmt.Sprintf("%s · %s", field, detail)
}
