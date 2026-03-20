package usecase

import (
	context "context"
	errors "errors"

	"github.com/leovilani/teste-tecnico/src/assistant/dto"
	"github.com/leovilani/teste-tecnico/src/assistant/mockdata"
	logger "github.com/leovilani/teste-tecnico/src/assistant/utils"
	"go.uber.org/zap"
)

var ErrCustomerIDRequired = errors.New("customerId is required")

type ProfileRepository interface {
	GetByCustomerID(ctx context.Context, customerID string) (mockdata.Profile, error)
}

type TransactionRepository interface {
	GetByCustomerID(ctx context.Context, customerID string) ([]mockdata.Transaction, error)
}

type AgentRepository interface {
	GetAssistant(ctx context.Context, payload dto.AgentRequestDTO) (*dto.AgentResponseDTO, error)
}

type GetAssistantUseCaseDTO struct {
	profileRepository     ProfileRepository
	transactionRepository TransactionRepository
	agentRepository       AgentRepository
}

func GetAssistantUseCase(
	profileRepository ProfileRepository,
	transactionRepository TransactionRepository,
	agentRepository AgentRepository,
) *GetAssistantUseCaseDTO {
	return &GetAssistantUseCaseDTO{
		profileRepository:     profileRepository,
		transactionRepository: transactionRepository,
		agentRepository:       agentRepository,
	}
}

func (uc *GetAssistantUseCaseDTO) Execute(ctx context.Context, customerID string) (*dto.GetAssistantDTO, error) {
	logger.Info("init GetAssistantUseCase", zap.String("customerId", customerID))

	if customerID == "" {
		return nil, ErrCustomerIDRequired
	}

	profile, err := uc.profileRepository.GetByCustomerID(ctx, customerID)
	if err != nil {
		logger.Error("failed to load profile", err, zap.String("customerId", customerID))
		return nil, err
	}

	transactions, err := uc.transactionRepository.GetByCustomerID(ctx, customerID)
	if err != nil {
		logger.Error("failed to load transactions", err, zap.String("customerId", customerID))
		return nil, err
	}

	agentResponse, err := uc.agentRepository.GetAssistant(ctx, dto.AgentRequestDTO{
		CustomerID:   customerID,
		Profile:      profile,
		Transactions: transactions,
	})
	if err != nil {
		logger.Error("failed to call agent", err, zap.String("customerId", customerID))
		return nil, err
	}

	logger.Info(
		"assistant data loaded",
		zap.String("customerId", customerID),
	)

	return &dto.GetAssistantDTO{
		CustomerID:   customerID,
		Profile:      profile,
		Transactions: transactions,
		Agent:        agentResponse,
	}, nil
}
