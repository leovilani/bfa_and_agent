from __future__ import annotations

import json
import os
from pathlib import Path
from typing import Any

from dotenv import load_dotenv
from google.genai import Client
from langgraph.graph import END, START, StateGraph

from agent.langgraph.state import AgentState
from agent.utils.logger import logger


KNOWLEDGE_BASE_PATH = Path(__file__).resolve().parent.parent / "rag" / "knowledge_base.txt"

load_dotenv()
DEFAULT_MODEL = os.getenv("MODEL", "gemini-2.0-flash")


def _load_documents() -> list[dict[str, str]]:
    raw_content = KNOWLEDGE_BASE_PATH.read_text(encoding="utf-8")
    chunks = [chunk.strip() for chunk in raw_content.split("\n\n") if chunk.strip()]
    documents: list[dict[str, str]] = []

    for chunk in chunks:
        first_line, _, body = chunk.partition("\n")
        doc_id = first_line.replace("[DOC_ID:", "").replace("]", "").strip()
        documents.append({"doc_id": doc_id, "content": body.strip()})

    return documents


def _tokenize(text: str) -> set[str]:
    normalized = (
        text.lower()
        .replace(".", " ")
        .replace(",", " ")
        .replace(":", " ")
        .replace(";", " ")
        .replace("/", " ")
        .replace("-", " ")
    )
    return {token for token in normalized.split() if token}


def plan_step(state: AgentState) -> AgentState:
    profile = state["profile"]
    transactions = state["transactions"]

    total_credits = sum(tx["amount"] for tx in transactions if tx["type"] == "credit")
    total_debits = sum(tx["amount"] for tx in transactions if tx["type"] == "debit")

    plan = ["summarize_customer_profile", "analyze_cash_flow"]
    if total_debits > total_credits:
        plan.append("review_cost_pressure")
    if profile["riskLevel"] == "high":
        plan.append("review_risk_exposure")
    if profile["accountBalance"] < profile["monthlyRevenue"] * 0.15:
        plan.append("review_liquidity")

    rag_query = " ".join(
        [
            state.get("user_message", ""),
            profile["segment"],
            profile["riskLevel"],
            "cash flow",
            "credit limit",
            "supplier cost",
        ]
    ).strip()

    return {"plan": plan, "rag_query": rag_query}


def retrieve_context_step(state: AgentState) -> AgentState:
    query_tokens = _tokenize(state.get("rag_query", ""))
    ranked_documents: list[tuple[int, dict[str, str]]] = []

    for doc in _load_documents():
        doc_tokens = _tokenize(doc["content"] + " " + doc["doc_id"])
        score = len(query_tokens.intersection(doc_tokens))
        ranked_documents.append((score, doc))

    ranked_documents.sort(key=lambda item: item[0], reverse=True)
    retrieved_docs = [doc for score, doc in ranked_documents if score > 0][:3]

    if not retrieved_docs:
        retrieved_docs = _load_documents()[:2]

    return {"retrieved_docs": retrieved_docs}


def analyze_customer_step(state: AgentState) -> AgentState:
    profile = state["profile"]
    transactions = state["transactions"]

    total_credits = sum(tx["amount"] for tx in transactions if tx["type"] == "credit")
    total_debits = sum(tx["amount"] for tx in transactions if tx["type"] == "debit")
    supplier_cost = sum(tx["amount"] for tx in transactions if tx["category"] == "supplier")
    largest_debit_category = _largest_debit_category(transactions)

    analysis = {
        "total_credits": total_credits,
        "total_debits": total_debits,
        "net_flow": total_credits - total_debits,
        "supplier_cost": supplier_cost,
        "largest_debit_category": largest_debit_category,
        "risk_level": profile["riskLevel"],
        "account_balance": profile["accountBalance"],
        "monthly_revenue": profile["monthlyRevenue"],
        "transaction_count": len(transactions),
    }

    return {"analysis": analysis}


def compose_response_step(state: AgentState) -> AgentState:
    retrieved_docs = state["retrieved_docs"]
    used_context = [doc["doc_id"] for doc in retrieved_docs]

    prompt = _build_prompt(state)

    try:
        genai_client = _get_genai_client()
        llm_response = genai_client.models.generate_content(
            model=DEFAULT_MODEL,
            contents=prompt,
        )
        parsed = _parse_llm_response(llm_response.text)
        return {
            "answer": parsed["answer"],
            "justification": parsed["justification"],
            "used_context": used_context,
        }
    except Exception:
        logger.exception(
            "LLM generation failed. customer_id=%s",
            state["customer_id"],
        )
        raise


def _largest_debit_category(transactions: list[dict[str, Any]]) -> str:
    totals: dict[str, float] = {}

    for tx in transactions:
        if tx["type"] != "debit":
            continue
        totals[tx["category"]] = totals.get(tx["category"], 0) + tx["amount"]

    if not totals:
        return ""

    return max(totals, key=totals.get)


def _build_prompt(state: AgentState) -> str:
    profile = state["profile"]
    analysis = state["analysis"]
    retrieved_docs = state["retrieved_docs"]
    knowledge = "\n\n".join(
        f"{doc['doc_id']}: {doc['content']}" for doc in retrieved_docs
    )

    prompt_payload = {
        "customer_id": state["customer_id"],
        "user_message": state.get("user_message", ""),
        "profile": profile,
        "analysis": analysis,
        "plan": state.get("plan", []),
        "retrieved_context_ids": [doc["doc_id"] for doc in retrieved_docs],
    }

    return f"""
Voce e um assistente financeiro para clientes PJ.
Analise os dados do cliente e gere recomendacoes objetivas.
Use o contexto recuperado da base de conhecimento quando ele for relevante.
Nao invente informacoes que nao estejam no contexto recebido.

Responda APENAS em JSON valido, sem markdown, usando este formato:
{{
  "answer": "texto curto e objetivo",
  "justification": ["ponto 1", "ponto 2", "ponto 3"]
}}

Dados estruturados:
{json.dumps(prompt_payload, ensure_ascii=False)}

Base de conhecimento recuperada:
{knowledge}
""".strip()


def _get_genai_client() -> Client:
    api_key = os.getenv("GEMINI_API_KEY")
    if not api_key:
        raise ValueError("GEMINI_API_KEY is not set")
    return Client(api_key=api_key)


def _parse_llm_response(response_text: str) -> dict[str, Any]:
    parsed = json.loads(response_text)
    answer = str(parsed["answer"]).strip()
    justification = [str(item).strip() for item in parsed["justification"] if str(item).strip()]
    return {"answer": answer, "justification": justification}


builder = StateGraph(AgentState)
builder.add_node("plan", plan_step)
builder.add_node("retrieve_context", retrieve_context_step)
builder.add_node("analyze_customer", analyze_customer_step)
builder.add_node("compose_response", compose_response_step)
builder.add_edge(START, "plan")
builder.add_edge("plan", "retrieve_context")
builder.add_edge("retrieve_context", "analyze_customer")
builder.add_edge("analyze_customer", "compose_response")
builder.add_edge("compose_response", END)

graph = builder.compile()
