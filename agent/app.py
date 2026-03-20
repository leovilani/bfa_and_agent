from fastapi import FastAPI

from agent.langgraph.agent_usecase import AgentUsecase
from agent.models.request_model import AgentRequest
from agent.models.response_model import AgentResponse

app = FastAPI(title="Assistant Agent", version="0.1.0")


@app.get("/healthz")
async def healthcheck() -> dict[str, str]:
    return {"status": "ok"}


@app.post("/v1/agent", response_model=AgentResponse)
async def get_agent_response(customer_info: AgentRequest) -> AgentResponse:
    return AgentUsecase().execute(customer_info)
