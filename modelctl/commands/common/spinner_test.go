package common

import (
	"bytes"
	"testing"
)

func TestStartProgressSpinnerNonTTYPrintsOnce(t *testing.T) {
	var buf bytes.Buffer
	stop := startProgressSpinner("Waiting for server to be ready", &buf, false)
	stop()

	want := "Waiting for server to be ready\n"
	if got := buf.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
