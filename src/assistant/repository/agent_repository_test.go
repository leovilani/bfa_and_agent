package repository

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leovilani/teste-tecnico/src/assistant/dto"
)

func TestAgentRepositoryGetAssistantSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST method, got %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"customer_id":"001","answer":"ok","justification":["j1"],"used_context":["doc-1"]}`))
	}))
	defer server.Close()

	t.Setenv("AGENT_URL", server.URL)

	repository := NewAgentRepository()
	response, err := repository.GetAssistant(context.Background(), dto.AgentRequestDTO{
		CustomerID: "001",
	})
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if response.CustomerID != "001" {
		t.Fatalf("expected customer_id 001, got %s", response.CustomerID)
	}

	if response.Answer != "ok" {
		t.Fatalf("expected answer ok, got %s", response.Answer)
	}
}

func TestAgentRepositoryGetAssistantReturnsErrorWhenAgentFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream error", http.StatusBadGateway)
	}))
	defer server.Close()

	t.Setenv("AGENT_URL", server.URL)

	repository := NewAgentRepository()
	_, err := repository.GetAssistant(context.Background(), dto.AgentRequestDTO{
		CustomerID: "001",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
