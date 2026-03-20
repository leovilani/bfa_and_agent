from typing import TypedDict


class AgentState(TypedDict, total=False):
    customer_id: str
    user_message: str
    profile: dict
    transactions: list[dict]
    plan: list[str]
    rag_query: str
    retrieved_docs: list[dict]
    analysis: dict
    answer: str
    justification: list[str]
    used_context: list[str]
