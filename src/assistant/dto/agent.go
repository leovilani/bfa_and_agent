package dto

import "github.com/leovilani/teste-tecnico/src/assistant/mockdata"

type AgentRequestDTO struct {
	CustomerID   string                 `json:"customerId"`
	Profile      mockdata.Profile       `json:"profile"`
	Transactions []mockdata.Transaction `json:"transactions"`
}

type AgentResponseDTO struct {
	CustomerID    string   `json:"customer_id"`
	Answer        string   `json:"answer"`
	Justification []string `json:"justification"`
	UsedContext   []string `json:"used_context"`
}
