package mockdata

import "fmt"

type Profile struct {
	CustomerID        string  `json:"customerId"`
	CompanyName       string  `json:"companyName"`
	Segment           string  `json:"segment"`
	MonthlyRevenue    float64 `json:"monthlyRevenue"`
	AccountBalance    float64 `json:"accountBalance"`
	CreditLimit       float64 `json:"creditLimit"`
	RiskLevel         string  `json:"riskLevel"`
	City              string  `json:"city"`
	State             string  `json:"state"`
	RelationshipYears int     `json:"relationshipYears"`
}

type Transaction struct {
	ID          string  `json:"id"`
	CustomerID  string  `json:"customerId"`
	Date        string  `json:"date"`
	Type        string  `json:"type"`
	Category    string  `json:"category"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
}

var profiles = map[string]Profile{
	"001": {
		CustomerID:        "001",
		CompanyName:       "Loja Avenida Ltda",
		Segment:           "varejo",
		MonthlyRevenue:    180000,
		AccountBalance:    25000,
		CreditLimit:       80000,
		RiskLevel:         "medium",
		City:              "Sao Paulo",
		State:             "SP",
		RelationshipYears: 4,
	},
	"002": {
		CustomerID:        "002",
		CompanyName:       "Metalurgica Horizonte",
		Segment:           "industria",
		MonthlyRevenue:    420000,
		AccountBalance:    110000,
		CreditLimit:       150000,
		RiskLevel:         "low",
		City:              "Campinas",
		State:             "SP",
		RelationshipYears: 9,
	},
	"003": {
		CustomerID:        "003",
		CompanyName:       "Distribuidora Nova Rota",
		Segment:           "logistica",
		MonthlyRevenue:    95000,
		AccountBalance:    5000,
		CreditLimit:       30000,
		RiskLevel:         "high",
		City:              "Belo Horizonte",
		State:             "MG",
		RelationshipYears: 1,
	},
}

var transactions = map[string][]Transaction{
	"001": {
		{ID: "tx-001", CustomerID: "001", Date: "2026-03-01", Type: "debit", Category: "supplier", Amount: 32000, Description: "Pagamento fornecedor textil"},
		{ID: "tx-002", CustomerID: "001", Date: "2026-03-03", Type: "credit", Category: "sales", Amount: 45000, Description: "Recebimento vendas da semana"},
		{ID: "tx-003", CustomerID: "001", Date: "2026-03-05", Type: "debit", Category: "payroll", Amount: 22000, Description: "Folha de pagamento"},
		{ID: "tx-004", CustomerID: "001", Date: "2026-03-08", Type: "debit", Category: "rent", Amount: 8000, Description: "Aluguel da loja principal"},
		{ID: "tx-005", CustomerID: "001", Date: "2026-03-10", Type: "credit", Category: "sales", Amount: 38000, Description: "Recebimento vendas online"},
		{ID: "tx-006", CustomerID: "001", Date: "2026-03-12", Type: "debit", Category: "supplier", Amount: 27000, Description: "Reposicao de estoque"},
		{ID: "tx-007", CustomerID: "001", Date: "2026-03-14", Type: "debit", Category: "utilities", Amount: 3500, Description: "Energia e internet"},
		{ID: "tx-008", CustomerID: "001", Date: "2026-03-15", Type: "credit", Category: "sales", Amount: 29000, Description: "Recebimento maquininhas"},
	},
	"002": {
		{ID: "tx-101", CustomerID: "002", Date: "2026-03-01", Type: "credit", Category: "contracts", Amount: 120000, Description: "Recebimento contrato automotivo"},
		{ID: "tx-102", CustomerID: "002", Date: "2026-03-04", Type: "debit", Category: "supplier", Amount: 58000, Description: "Compra de aco e insumos"},
		{ID: "tx-103", CustomerID: "002", Date: "2026-03-05", Type: "debit", Category: "payroll", Amount: 46000, Description: "Folha de pagamento industrial"},
		{ID: "tx-104", CustomerID: "002", Date: "2026-03-07", Type: "credit", Category: "contracts", Amount: 98000, Description: "Recebimento lote entregue"},
		{ID: "tx-105", CustomerID: "002", Date: "2026-03-09", Type: "debit", Category: "maintenance", Amount: 12000, Description: "Manutencao de maquinas"},
		{ID: "tx-106", CustomerID: "002", Date: "2026-03-11", Type: "debit", Category: "taxes", Amount: 28000, Description: "Pagamento de tributos"},
		{ID: "tx-107", CustomerID: "002", Date: "2026-03-13", Type: "credit", Category: "contracts", Amount: 135000, Description: "Recebimento de pedido recorrente"},
		{ID: "tx-108", CustomerID: "002", Date: "2026-03-15", Type: "debit", Category: "logistics", Amount: 18000, Description: "Frete e distribuicao"},
	},
	"003": {
		{ID: "tx-201", CustomerID: "003", Date: "2026-03-01", Type: "debit", Category: "fuel", Amount: 12000, Description: "Abastecimento da frota"},
		{ID: "tx-202", CustomerID: "003", Date: "2026-03-02", Type: "debit", Category: "maintenance", Amount: 8500, Description: "Manutencao emergencial de veiculo"},
		{ID: "tx-203", CustomerID: "003", Date: "2026-03-04", Type: "credit", Category: "services", Amount: 14000, Description: "Recebimento contrato regional"},
		{ID: "tx-204", CustomerID: "003", Date: "2026-03-06", Type: "debit", Category: "payroll", Amount: 18000, Description: "Folha de motoristas"},
		{ID: "tx-205", CustomerID: "003", Date: "2026-03-09", Type: "debit", Category: "fuel", Amount: 10500, Description: "Abastecimento adicional"},
		{ID: "tx-206", CustomerID: "003", Date: "2026-03-10", Type: "credit", Category: "services", Amount: 9000, Description: "Recebimento cliente avulso"},
		{ID: "tx-207", CustomerID: "003", Date: "2026-03-12", Type: "debit", Category: "loan_payment", Amount: 7000, Description: "Parcela de financiamento"},
		{ID: "tx-208", CustomerID: "003", Date: "2026-03-14", Type: "debit", Category: "tolls", Amount: 2200, Description: "Pedagios da operacao"},
	},
}

func GetProfileByCustomerID(customerID string) (Profile, error) {
	profile, ok := profiles[customerID]
	if !ok {
		return Profile{}, fmt.Errorf("profile not found for customerId %s", customerID)
	}

	return profile, nil
}

func GetTransactionsByCustomerID(customerID string) ([]Transaction, error) {
	customerTransactions, ok := transactions[customerID]
	if !ok {
		return nil, fmt.Errorf("transactions not found for customerId %s", customerID)
	}

	return customerTransactions, nil
}
