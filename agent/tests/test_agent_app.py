import unittest
from unittest.mock import patch

from fastapi.testclient import TestClient

from agent.app import app
from agent.langgraph.graph import KNOWLEDGE_BASE_PATH


class AgentAppTestCase(unittest.TestCase):
    def setUp(self) -> None:
        self.client = TestClient(app)

    def test_knowledge_base_path_exists(self) -> None:
        self.assertTrue(KNOWLEDGE_BASE_PATH.exists())

    def test_post_agent_returns_expected_response(self) -> None:
        payload = {
            "customerId": "cust-123",
            "profile": {
                "customerId": "cust-123",
                "companyName": "Empresa XPTO",
                "segment": "varejo",
                "monthlyRevenue": 100000.0,
                "accountBalance": 25000.0,
                "creditLimit": 50000.0,
                "riskLevel": "medium",
                "city": "Sao Paulo",
                "state": "SP",
                "relationshipYears": 3,
            },
            "transactions": [
                {
                    "id": "tx-1",
                    "customerId": "cust-123",
                    "date": "2026-03-01",
                    "type": "credit",
                    "category": "sales",
                    "amount": 5000.0,
                    "description": "Recebimento",
                }
            ],
        }

        mocked_state = {
            "customer_id": "cust-123",
            "answer": "Analise concluida.",
            "justification": ["Fluxo validado."],
            "used_context": ["DOC-001"],
        }

        with patch("agent.langgraph.agent_usecase.graph.invoke", return_value=mocked_state) as invoke_mock:
            response = self.client.post("/v1/agent", json=payload)

        self.assertEqual(response.status_code, 200)
        self.assertEqual(
            response.json(),
            {
                "customer_id": "cust-123",
                "answer": "Analise concluida.",
                "justification": ["Fluxo validado."],
                "used_context": ["DOC-001"],
            },
        )
        invoke_mock.assert_called_once()


if __name__ == "__main__":
    unittest.main()
