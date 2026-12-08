package webhook

import (
	"errors"
	"testing"
)

func TestHistorySyncSurvivesARejectedChunk(t *testing.T) {
	if !keepSyncing(nil) || !keepSyncing(&ResponseError{StatusCode: 500}) {
		t.Fatal("history sync stopped after the app answered")
	}
	if keepSyncing(errors.New("connection refused")) {
		t.Fatal("history sync kept going while the app was unreachable")
	}
}
