package app

import (
	"testing"

	"inbox/internal/config"
)

func TestNew(t *testing.T) {
	a := New(config.Config{Namespace: "TW.XX"})
	if a == nil {
		t.Fatal("expected app instance")
	}
}
