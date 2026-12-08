package webhook

import (
	"encoding/json"
	"testing"

	"github.com/mjarkk/whatsapp-dev/go/state"
)

func TestFailedDeliveryKeepsStatusCode(t *testing.T) {
	state.PhoneNumber.Set("31600000000")
	value := M{"statuses": []M{{"status": "read", "recipient_id": "31612345678"}}}
	id := recordDelivery("messages", value, []byte(`{}`), DeliverySending)

	finishDelivery(id, &ResponseError{StatusCode: 502})

	got := Deliveries()[len(Deliveries())-1]
	if got.ID != id || got.Status != DeliveryFailed || got.StatusCode != 502 {
		t.Fatalf("unexpected delivery: %+v", got)
	}
	if got.Kind != "messages · read" || got.PhoneNumber != "31612345678" {
		t.Fatalf("unexpected kind or customer: %+v", got)
	}
}

func TestEchoIsAboutTheCustomerNotTheBusiness(t *testing.T) {
	state.PhoneNumber.Set("31600000000")
	value := M{"message_echoes": []M{{"from": "31600000000", "to": "31612345678", "type": "text"}}}
	if got := customerNumber(value); got != "31612345678" {
		t.Fatalf("customer = %q", got)
	}
}

func TestEmptyLogEncodesAsList(t *testing.T) {
	deliveriesLock.Lock()
	saved := deliveries
	deliveries = nil
	deliveriesLock.Unlock()
	t.Cleanup(func() {
		deliveriesLock.Lock()
		deliveries = saved
		deliveriesLock.Unlock()
	})

	out, err := json.Marshal(Deliveries())
	if err != nil || string(out) != "[]" {
		t.Fatalf("empty log encodes as %s (%v)", out, err)
	}
}
