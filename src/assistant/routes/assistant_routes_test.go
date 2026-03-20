package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestInitRoutesHealthz(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	InitRoutes(&router.RouterGroup)

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestInitRoutesGetAssistantSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	agentServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"customer_id":"001","answer":"resposta do agente","justification":["ponto 1"],"used_context":["cash_flow_guidance"]}`))
	}))
	defer agentServer.Close()

	t.Setenv("AGENT_URL", agentServer.URL)

	router := gin.New()
	InitRoutes(&router.RouterGroup)

	request := httptest.NewRequest(http.MethodGet, "/v1/assistant/001", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestInitRoutesGetAssistantReturnsInternalServerErrorWhenAgentFails(t *testing.T) {
	gin.SetMode(gin.TestMode)

	agentServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "agent failure", http.StatusBadGateway)
	}))
	defer agentServer.Close()

	t.Setenv("AGENT_URL", agentServer.URL)

	router := gin.New()
	InitRoutes(&router.RouterGroup)

	request := httptest.NewRequest(http.MethodGet, "/v1/assistant/001", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}
}
