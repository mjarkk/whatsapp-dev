package webhook

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

type M map[string]any

// Deliver posts one signed payload to the app, retrying failures as Meta does; tests swap it to capture payloads.
var Deliver = makeWebhookRequestWithJitter

// ForcedRedeliveries makes some delivered webhooks arrive again, as Meta's do; tests turn it off to see each webhook once.
var ForcedRedeliveries = true

type heldDelivery struct {
	id      uint64
	payload []byte
}

var (
	heldLock sync.Mutex
	held     []heldDelivery
)

// SetMetaUnreachable holds webhooks while Meta is "down" and delivers the held ones, in order, once it is back.
func SetMetaUnreachable(unreachable bool) {
	heldLock.Lock()
	defer heldLock.Unlock()

	state.MetaUnreachable.Set(unreachable)
	if unreachable || len(held) == 0 {
		return
	}

	release := held
	held = nil
	go func() {
		for _, h := range release {
			updateDelivery(h.id, DeliverySending, nil)
			finishDelivery(h.id, Deliver(h.payload))
		}
	}()
}

// Reset empties the delivery log and brings Meta back up, dropping the held webhooks instead of delivering them.
func Reset() {
	heldLock.Lock()
	held = nil
	state.MetaUnreachable.Set(false)
	heldLock.Unlock()

	deliveriesLock.Lock()
	deliveries = nil
	deliveriesLock.Unlock()
}

func HeldCount() int {
	heldLock.Lock()
	defer heldLock.Unlock()
	return len(held)
}

func logDeliveryErr(err error) {
	if err != nil {
		fmt.Println("failed to call webhook, error response:", err.Error())
	}
}

func deliver(field string, value M, payload []byte, awaitResponse bool) error {
	heldLock.Lock()
	if state.MetaUnreachable.Get() {
		id := recordDelivery(field, value, payload, DeliveryHeld)
		held = append(held, heldDelivery{id: id, payload: payload})
		heldLock.Unlock()
		websocket.SendJSON(M{"type": "account"})
		return nil
	}
	heldLock.Unlock()

	attempt := func() error {
		id := recordDelivery(field, value, payload, DeliverySending)
		err := Deliver(payload)
		finishDelivery(id, err)
		return err
	}
	if !awaitResponse {
		go func() {
			if attempt() == nil {
				redeliverSometimes(attempt)
			}
		}()
		return nil
	}
	err := attempt()
	if err == nil {
		go redeliverSometimes(attempt)
	}
	return err
}

// redeliverSometimes sends about 20% of delivered webhooks again and 2% a third time, like Meta,
// because apps that do not deduplicate break on it. Each redelivery is its own log entry.
func redeliverSometimes(attempt func() error) {
	if !ForcedRedeliveries || rand.Intn(100) > 20 {
		return
	}
	time.Sleep(time.Duration(rand.Int63n(int64(time.Second * 10))))
	if attempt() != nil || rand.Intn(100) > 10 {
		return
	}
	time.Sleep(time.Duration(rand.Int63n(int64(time.Minute))))
	attempt()
}

// entry.time is only part of account_update payloads in Meta's examples.
func send(entryID string, withTime bool, field string, value M, awaitResponse bool) error {
	entry := M{
		"id":      entryID,
		"changes": []M{{"value": value, "field": field}},
	}
	if withTime {
		entry["time"] = time.Now().Unix()
	}
	payload, err := json.Marshal(M{
		"object": "whatsapp_business_account",
		"entry":  []M{entry},
	})
	if err != nil {
		return err
	}
	return deliver(field, value, payload, awaitResponse)
}

// sendForNumber drops the webhook once the business disconnected the number: Meta stops sending its traffic to the app.
func sendForNumber(field string, value M, awaitResponse bool) error {
	account, err := models.GetAccount()
	if err != nil {
		return err
	}
	if account.Disconnected() {
		fmt.Println("not calling webhook, the number is disconnected from the app:", field)
		return nil
	}

	value["messaging_product"] = "whatsapp"
	value["metadata"] = M{
		"display_phone_number": state.PhoneNumber.Get(),
		"phone_number_id":      state.PhoneNumberID.Get(),
	}
	return send(state.WabaID.Get(), false, field, value, awaitResponse)
}
