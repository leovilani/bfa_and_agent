package repository

import (
	bytes "bytes"
	context "context"
	encodingjson "encoding/json"
	fmt "fmt"
	http "net/http"
	os "os"
	time "time"

	"github.com/leovilani/teste-tecnico/src/assistant/dto"
)

type AgentRepository struct {
	client   *http.Client
	endpoint string
}

func NewAgentRepository() *AgentRepository {
	endpoint := os.Getenv("AGENT_URL")
	if endpoint == "" {
		endpoint = "http://localhost:8000/v1/agent"
	}

	return &AgentRepository{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		endpoint: endpoint,
	}
}

func (r *AgentRepository) GetAssistant(ctx context.Context, payload dto.AgentRequestDTO) (*dto.AgentResponseDTO, error) {
	requestBody, err := encodingjson.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal agent request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint, bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create agent request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := r.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("failed to call agent endpoint: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("agent returned status %d", response.StatusCode)
	}

	var agentResponse dto.AgentResponseDTO
	if err := encodingjson.NewDecoder(response.Body).Decode(&agentResponse); err != nil {
		return nil, fmt.Errorf("failed to decode agent response: %w", err)
	}

	return &agentResponse, nil
}
