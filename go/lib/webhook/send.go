package webhook

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

type M map[string]any

// Deliver posts one signed payload to the app; tests swap it to capture payloads.
var Deliver = makeWebhookRequestWithRandomForcedRetries

var (
	heldLock sync.Mutex
	held     [][]byte
)

// SetMetaUnreachable holds webhooks while Meta is "down" and delivers the held ones, in order, once it is back.
func SetMetaUnreachable(unreachable bool) {
	heldLock.Lock()
	defer heldLock.Unlock()

	state.MetaUnreachable.Set(unreachable)
	if unreachable || len(held) == 0 {
		return
	}

	payloads := held
	held = nil
	go func() {
		for _, payload := range payloads {
			logDeliveryErr(Deliver(payload))
		}
	}()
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

func deliver(payload []byte, awaitResponse bool) error {
	heldLock.Lock()
	if state.MetaUnreachable.Get() {
		held = append(held, payload)
		heldLock.Unlock()
		websocket.SendJSON(M{"type": "account"})
		return nil
	}
	heldLock.Unlock()

	if awaitResponse {
		return Deliver(payload)
	}
	go func() { logDeliveryErr(Deliver(payload)) }()
	return nil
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
	return deliver(payload, awaitResponse)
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
