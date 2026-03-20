from agent.langgraph.graph import graph
from agent.models.request_model import AgentRequest
from agent.models.response_model import AgentResponse


class AgentUsecase:
    def execute(self, customer_info: AgentRequest) -> AgentResponse:
        state = graph.invoke(
            {
                "customer_id": customer_info.customer_id,
                "user_message": "Gere uma analise financeira e recomendacoes para este cliente PJ.",
                "profile": customer_info.profile.model_dump(by_alias=True),
                "transactions": [
                    transaction.model_dump(by_alias=True)
                    for transaction in customer_info.transactions
                ],
            }
        )

        return AgentResponse(
            customer_id=state["customer_id"],
            answer=state["answer"],
            justification=state["justification"],
            used_context=state["used_context"],
        )
