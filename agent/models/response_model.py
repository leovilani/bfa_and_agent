from pydantic import BaseModel


class AgentResponse(BaseModel):
    customer_id: str
    answer: str
    justification: list[str]
    used_context: list[str]
