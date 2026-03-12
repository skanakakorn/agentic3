"""FastAPI server for the Transfer Agent."""

import uvicorn
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel
from typing import Optional
from agent import TransferAgent

app = FastAPI(title="Transfer Agent")
agent = TransferAgent()


class SessionInfo(BaseModel):
    intent: str = "TRANSFER_MONEY"
    collected_slots: dict = {}
    missing_fields: list = []


class AgentQueryRequest(BaseModel):
    query: str
    user_id: str = "user123"
    conversation_id: str = ""
    session: Optional[SessionInfo] = None


class HotPathCommand(BaseModel):
    intent: str
    slots: dict


class AgentQueryResponse(BaseModel):
    action: str  # ASK_USER, READY_FOR_HOT_PATH, FINAL_RESPONSE
    message: str
    missing_fields: list = []
    updated_slots: dict = {}
    hot_path_command: Optional[HotPathCommand] = None


@app.post("/v1/agent/query", response_model=AgentQueryResponse)
async def agent_query(request: AgentQueryRequest):
    """Handle agent query - multi-turn conversation for slot collection."""
    
    # Get collected slots from session
    collected_slots = {}
    if request.session:
        collected_slots = request.session.collected_slots.copy()
    
    # Process with agent
    result = await agent.process(
        query=request.query,
        user_id=request.user_id,
        collected_slots=collected_slots
    )
    
    # Build response
    response = AgentQueryResponse(
        action=result.get("action", "ASK_USER"),
        message=result.get("message", ""),
        missing_fields=result.get("missing_fields", []),
        updated_slots=result.get("updated_slots", {})
    )
    
    if result.get("hot_path_command"):
        response.hot_path_command = HotPathCommand(**result["hot_path_command"])
    
    return response


@app.get("/health")
async def health():
    """Health check endpoint."""
    return {"status": "ok"}


if __name__ == "__main__":
    print("Transfer Agent starting on :8087")
    uvicorn.run(app, host="0.0.0.0", port=8087)

