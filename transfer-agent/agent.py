"""ReAct agent for money transfer with multi-turn conversation."""

import json
import os
import re
from typing import Optional
from openai import AsyncOpenAI
from tools import TOOLS, execute_tool

SYSTEM_PROMPT = """You are a money transfer assistant. Your job is to collect information needed for a transfer.

Required information:
- amount: How much to transfer (positive number)
- payee: Who to send money to (must be resolved to payee_id using the resolve_payee tool)

Instructions:
1. Extract amount and payee from user message
2. If the user hasn't specified a recipient, use the list_payees tool to show available payees
3. If the user specifies a payee name, use resolve_payee tool to validate the recipient
4. If payee not found, ask user for a valid name or show the list of available payees
5. Once you have amount AND resolved payee_id, signal that you're ready

Be concise and friendly. When asking for information, be specific about what you need."""


class TransferAgent:
    def __init__(self):
        api_key = os.getenv("OPENAI_API_KEY")
        self.client = AsyncOpenAI(api_key=api_key) if api_key else None
        self.max_iterations = 5

    async def process(
        self,
        query: str,
        user_id: str,
        collected_slots: dict
    ) -> dict:
        """Process a user query and return the agent response."""
        
        # Build conversation messages
        messages = [{"role": "system", "content": SYSTEM_PROMPT}]
        
        # Add context about already collected slots
        if collected_slots:
            context = f"Already collected information: {json.dumps(collected_slots)}"
            messages.append({"role": "system", "content": context})
        
        messages.append({"role": "user", "content": query})
        
        # If no OpenAI client, use fallback logic
        if not self.client:
            return await self._fallback_process(query, user_id, collected_slots)
        
        # ReAct loop
        for _ in range(self.max_iterations):
            response = await self.client.chat.completions.create(
                model="gpt-4.1-nano",
                messages=messages,
                tools=TOOLS,
                tool_choice="auto",
                temperature=0.3
            )
            
            assistant_message = response.choices[0].message
            messages.append(assistant_message)
            
            # Check for tool calls
            if assistant_message.tool_calls:
                for tool_call in assistant_message.tool_calls:
                    tool_name = tool_call.function.name
                    arguments = json.loads(tool_call.function.arguments)
                    
                    # Execute tool
                    result = await execute_tool(tool_name, arguments, user_id)
                    
                    # Extract slots from tool results
                    self._extract_slots(tool_name, result, collected_slots)
                    
                    # Add tool result to messages
                    messages.append({
                        "role": "tool",
                        "tool_call_id": tool_call.id,
                        "content": json.dumps(result)
                    })
            else:
                # No tool calls, LLM is done reasoning
                break
        
        # Check if ready for handoff
        if self._is_ready_for_handoff(collected_slots):
            return {
                "action": "READY_FOR_HOT_PATH",
                "message": f"Ready to transfer ฿{collected_slots['amount']} to {collected_slots.get('payee_name', 'recipient')}",
                "hot_path_command": {
                    "intent": "TRANSFER_MONEY",
                    "slots": collected_slots
                }
            }
        
        # Need more info
        final_message = messages[-1].content if hasattr(messages[-1], 'content') else str(messages[-1])
        missing = self._get_missing_fields(collected_slots)
        
        return {
            "action": "ASK_USER",
            "message": final_message,
            "missing_fields": missing,
            "updated_slots": collected_slots
        }

    def _extract_slots(self, tool_name: str, result: dict, slots: dict):
        """Extract slots from tool results."""
        if tool_name == "resolve_payee" and result.get("resolved"):
            payee = result.get("payee", {})
            slots["payee_id"] = payee.get("payee_id")
            slots["payee_name"] = payee.get("name")

    def _is_ready_for_handoff(self, slots: dict) -> bool:
        """Check if all required slots are collected."""
        return slots.get("amount") is not None and slots.get("payee_id") is not None

    def _get_missing_fields(self, slots: dict) -> list:
        """Return list of missing required fields."""
        missing = []
        if slots.get("amount") is None:
            missing.append("amount")
        if slots.get("payee_id") is None:
            missing.append("payee_id")
        return missing

    async def _fallback_process(self, query: str, user_id: str, slots: dict) -> dict:
        """Fallback processing when OpenAI is not available."""
        # Simple extraction
        amount_match = re.search(r'(\d+(?:\.\d+)?)\s*(?:baht|฿)?', query.lower())
        if amount_match:
            slots["amount"] = float(amount_match.group(1))

        # Try to resolve payee from common words
        for word in ["mom", "dad", "john", "john smith"]:
            if word in query.lower():
                result = await execute_tool("resolve_payee", {"query": word}, user_id)
                self._extract_slots("resolve_payee", result, slots)
                break

        if self._is_ready_for_handoff(slots):
            return {
                "action": "READY_FOR_HOT_PATH",
                "message": f"Ready to transfer ฿{slots['amount']} to {slots.get('payee_name', 'recipient')}",
                "hot_path_command": {"intent": "TRANSFER_MONEY", "slots": slots}
            }

        missing = self._get_missing_fields(slots)
        if "amount" in missing:
            msg = "How much would you like to transfer?"
        else:
            # List available payees
            payees_result = await execute_tool("list_payees", {}, user_id)
            if "payees" in payees_result:
                payee_names = [p["name"] for p in payees_result["payees"]]
                msg = f"Who would you like to send money to? Available payees: {', '.join(payee_names)}"
            else:
                msg = "Who would you like to send money to?"

        return {"action": "ASK_USER", "message": msg, "missing_fields": missing, "updated_slots": slots}

