"""Tool definitions and execution for the Transfer Agent."""

import httpx
import os

ACCOUNT_AGENT_URL = os.getenv("ACCOUNT_AGENT_URL", "http://localhost:8082")

# Tool definitions for OpenAI function calling
TOOLS = [
    {
        "type": "function",
        "function": {
            "name": "list_payees",
            "description": "List all available payees that the user can send money to. Use this when the user hasn't specified a recipient.",
            "parameters": {
                "type": "object",
                "properties": {},
                "required": []
            }
        }
    },
    {
        "type": "function",
        "function": {
            "name": "resolve_payee",
            "description": "Resolve a payee by name or nickname. Returns payee details if found.",
            "parameters": {
                "type": "object",
                "properties": {
                    "query": {
                        "type": "string",
                        "description": "The payee name or nickname to search for"
                    }
                },
                "required": ["query"]
            }
        }
    },
    {
        "type": "function",
        "function": {
            "name": "get_balance",
            "description": "Get the user's current account balance",
            "parameters": {
                "type": "object",
                "properties": {},
                "required": []
            }
        }
    },
    {
        "type": "function",
        "function": {
            "name": "get_limits",
            "description": "Get the user's transfer limits",
            "parameters": {
                "type": "object",
                "properties": {},
                "required": []
            }
        }
    }
]


async def execute_tool(tool_name: str, arguments: dict, user_id: str) -> dict:
    """Execute a tool by calling the Account Agent Skills API."""
    async with httpx.AsyncClient() as client:
        try:
            if tool_name == "list_payees":
                response = await client.get(
                    f"{ACCOUNT_AGENT_URL}/v1/skills/payee/list",
                    params={"user_id": user_id}
                )
                return response.json()

            elif tool_name == "resolve_payee":
                response = await client.post(
                    f"{ACCOUNT_AGENT_URL}/v1/skills/payee/resolve",
                    json={"user_id": user_id, "query": arguments.get("query", "")}
                )
                return response.json()

            elif tool_name == "get_balance":
                response = await client.get(
                    f"{ACCOUNT_AGENT_URL}/v1/skills/balance",
                    params={"user_id": user_id}
                )
                return response.json()

            elif tool_name == "get_limits":
                response = await client.get(
                    f"{ACCOUNT_AGENT_URL}/v1/skills/limits",
                    params={"user_id": user_id}
                )
                return response.json()

            else:
                return {"error": f"Unknown tool: {tool_name}"}

        except Exception as e:
            return {"error": str(e)}

