package picard

import (
	"database/sql"
	"slices"
	"testing"
)

func TestNewConnectionRegistersCustomDriverWhenServiceNameSet(t *testing.T) {
	name := "picard-test-custom-driver"
	svc := "my-service"

	err := NewConnection(ConnectionProps{
		// Nothing listens here, so Ping fails. We only care that the driver name resolved.
		ConnString:  "postgres://u:p@127.0.0.1:1/db?sslmode=disable&connect_timeout=1",
		Driver:      name,
		ServiceName: &svc,
	})

	if !slices.Contains(sql.Drivers(), name) {
		t.Fatalf("expected driver %q to be registered", name)
	}
	if err == nil {
		t.Fatal("expected a connection error, got nil")
	}

	// Calling again must not panic on duplicate registration.
	_ = NewConnection(ConnectionProps{
		ConnString:  "postgres://u:p@127.0.0.1:1/db?sslmode=disable&connect_timeout=1",
		Driver:      name,
		ServiceName: &svc,
	})
}

func TestNewConnectionUnknownDriverWithoutServiceName(t *testing.T) {
	err := NewConnection(ConnectionProps{ConnString: "x", Driver: "picard-test-not-registered"})
	if err == nil {
		t.Fatal("expected unknown driver error")
	}
}
