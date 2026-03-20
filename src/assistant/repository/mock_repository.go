package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/leovilani/teste-tecnico/src/assistant/mockdata"
)

var (
	ErrProfileNotFound      = errors.New("profile not found")
	ErrTransactionsNotFound = errors.New("transactions not found")
)

type MockProfileRepository struct{}

func NewMockProfileRepository() *MockProfileRepository {
	return &MockProfileRepository{}
}

func (r *MockProfileRepository) GetByCustomerID(ctx context.Context, customerID string) (mockdata.Profile, error) {
	profile, err := mockdata.GetProfileByCustomerID(customerID)
	if err != nil {
		if strings.Contains(err.Error(), "profile not found") {
			return mockdata.Profile{}, ErrProfileNotFound
		}

		return mockdata.Profile{}, err
	}

	return profile, nil
}

type MockTransactionRepository struct{}

func NewMockTransactionRepository() *MockTransactionRepository {
	return &MockTransactionRepository{}
}

func (r *MockTransactionRepository) GetByCustomerID(ctx context.Context, customerID string) ([]mockdata.Transaction, error) {
	transactions, err := mockdata.GetTransactionsByCustomerID(customerID)
	if err != nil {
		if strings.Contains(err.Error(), "transactions not found") {
			return nil, ErrTransactionsNotFound
		}

		return nil, err
	}

	return transactions, nil
}
