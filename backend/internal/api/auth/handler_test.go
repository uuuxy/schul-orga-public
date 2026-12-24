package auth

import (
	"testing"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/store"
)

func TestNewHandler(t *testing.T) {
	mockStore := &store.MockStore{}
	cfg := &config.Config{}

	h := NewHandler(mockStore, cfg)

	if h == nil {
		t.Fatal("Expected NewHandler to return a non-nil Handler")
	}

	if h.store != mockStore {
		t.Errorf("Expected store to be %v, got %v", mockStore, h.store)
	}

	if h.config != cfg {
		t.Errorf("Expected config to be %v, got %v", cfg, h.config)
	}
}
