package telemetry

import (
	"testing"

	"go.opentelemetry.io/otel/trace/noop"
)

// A restore returned by an earlier SetTracerProvider must not undo a
// provider installed after it.
func TestSetTracerProviderRestoreDoesNotClobberNewer(t *testing.T) {
	t.Cleanup(func() { SetTracerProvider(nil) })
	SetTracerProvider(nil)

	restoreFirst := SetTracerProvider(noop.NewTracerProvider())
	restoreSecond := SetTracerProvider(noop.NewTracerProvider())

	restoreFirst()
	if !Enabled() {
		t.Fatal("stale restore turned spans off; the newer provider should still be active")
	}
	restoreSecond()
	if Enabled() {
		t.Fatal("restoring the current provider should turn spans back off")
	}
}
