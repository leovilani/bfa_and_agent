package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/leovilani/teste-tecnico/src/assistant/dto"
	"github.com/leovilani/teste-tecnico/src/assistant/mockdata"
)

type stubProfileRepository struct {
	profile mockdata.Profile
	err     error
}

func (r stubProfileRepository) GetByCustomerID(ctx context.Context, customerID string) (mockdata.Profile, error) {
	return r.profile, r.err
}

type stubTransactionRepository struct {
	transactions []mockdata.Transaction
	err          error
}

func (r stubTransactionRepository) GetByCustomerID(ctx context.Context, customerID string) ([]mockdata.Transaction, error) {
	return r.transactions, r.err
}

type stubAgentRepository struct {
	response *dto.AgentResponseDTO
	err      error
}

func (r stubAgentRepository) GetAssistant(ctx context.Context, payload dto.AgentRequestDTO) (*dto.AgentResponseDTO, error) {
	return r.response, r.err
}

func TestGetAssistantUseCaseExecuteSuccess(t *testing.T) {
	useCase := GetAssistantUseCase(
		stubProfileRepository{
			profile: mockdata.Profile{
				CustomerID:     "001",
				CompanyName:    "Loja Avenida Ltda",
				Segment:        "varejo",
				MonthlyRevenue: 180000,
				AccountBalance: 25000,
				CreditLimit:    80000,
				RiskLevel:      "medium",
			},
		},
		stubTransactionRepository{
			transactions: []mockdata.Transaction{
				{ID: "tx-1", CustomerID: "001", Type: "credit", Amount: 1000},
			},
		},
		stubAgentRepository{
			response: &dto.AgentResponseDTO{
				CustomerID:    "001",
				Answer:        "resposta",
				Justification: []string{"item"},
				UsedContext:   []string{"doc-1"},
			},
		},
	)

	response, err := useCase.Execute(context.Background(), "001")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if response.CustomerID != "001" {
		t.Fatalf("expected customerId 001, got %s", response.CustomerID)
	}

	if response.Agent == nil {
		t.Fatal("expected agent response, got nil")
	}

	if response.Agent.Answer != "resposta" {
		t.Fatalf("expected agent answer resposta, got %s", response.Agent.Answer)
	}
}

func TestGetAssistantUseCaseExecuteReturnsErrorWhenCustomerIDIsEmpty(t *testing.T) {
	useCase := GetAssistantUseCase(
		stubProfileRepository{},
		stubTransactionRepository{},
		stubAgentRepository{},
	)

	_, err := useCase.Execute(context.Background(), "")
	if !errors.Is(err, ErrCustomerIDRequired) {
		t.Fatalf("expected ErrCustomerIDRequired, got %v", err)
	}
}

func TestGetAssistantUseCaseExecuteReturnsProfileError(t *testing.T) {
	expectedErr := errors.New("profile error")

	useCase := GetAssistantUseCase(
		stubProfileRepository{err: expectedErr},
		stubTransactionRepository{},
		stubAgentRepository{},
	)

	_, err := useCase.Execute(context.Background(), "001")
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected profile error, got %v", err)
	}
}

func TestGetAssistantUseCaseExecuteReturnsAgentError(t *testing.T) {
	expectedErr := errors.New("agent error")

	useCase := GetAssistantUseCase(
		stubProfileRepository{
			profile: mockdata.Profile{CustomerID: "001"},
		},
		stubTransactionRepository{
			transactions: []mockdata.Transaction{{ID: "tx-1", CustomerID: "001"}},
		},
		stubAgentRepository{err: expectedErr},
	)

	_, err := useCase.Execute(context.Background(), "001")
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected agent error, got %v", err)
	}
}
