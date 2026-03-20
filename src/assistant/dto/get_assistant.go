package dto

import "github.com/leovilani/teste-tecnico/src/assistant/mockdata"

type GetAssistantDTO struct {
	CustomerID   string                 `json:"customerId"`
	Profile      mockdata.Profile       `json:"profile"`
	Transactions []mockdata.Transaction `json:"transactions"`
	Agent        *AgentResponseDTO      `json:"agent"`
}
