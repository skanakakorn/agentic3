# Agentic Example Specification

A simplified teaching example of the **Tri-Cognitive Architecture** with 3 microservices + Temporal.

## 1. Overview

### 1.1 Goals

- Demonstrate tri-cognitive architecture (Router → Hot Path / Cold Path)
- Show multi-turn LLM conversation with slot collection
- Show agent-to-agent communication via HTTP
- Use Temporal for transactional workflows
- Keep it minimal for teaching purposes

### 1.2 Constraints

- Single LLM: OpenAI `gpt-4.1-nano`
- Simple web interface (single HTML page with fetch API)
- In-memory state (no Redis, no PostgreSQL)
- 2 intents only: `CHECK_BALANCE`, `TRANSFER_MONEY`
- 2 agents: Account Agent (Go), Transfer Agent (Python)

---

## 2. Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         Web Browser (index.html)                            │
│                                     │                                       │
│                                     ▼                                       │
│  ┌───────────────────────────────────────────────────────────────────────┐  │
│  │                     ROUTER (Go) :8081                                 │  │
│  │  • Serves static web UI (index.html)                                  │  │
│  │  • LLM intent classification (gpt-4.1-nano)                           │  │
│  │  • Route: CHECK_BALANCE → Account Agent                               │  │
│  │  • Route: TRANSFER_MONEY → Cold Path or Hot Path                      │  │
│  │  • Session state (in-memory)                                          │  │
│  └───────────────────────────────────────────────────────────────────────┘  │
│                    │                │                    │                  │
│      TRANSFER      │   CHECK        │                    │ TRANSFER         │
│      (incomplete)  │   BALANCE      │                    │ (complete)       │
│                    ▼                ▼                    ▼                  │
│  ┌────────────────────┐  ┌────────────────┐  ┌────────────────────────────┐ │
│  │ Transfer Agent     │  │ Account Agent  │  │ Temporal + Account Agent   │ │
│  │ (Python) :8087     │  │ (Go) :8082     │  │ (Hot Path)                 │ │
│  │ COLD PATH          │  │ LLM response   │  │ TransferWorkflow           │ │
│  │ • Multi-turn       │  │ • No tools     │  │ • CheckBalance             │ │
│  │ • Tool calls ──────┼──┼───────────────►│  │ • CheckLimits              │ │
│  │ • Slot collection  │  │ Skills APIs    │  │ • ExecuteTransfer          │ │
│  └────────────────────┘  └────────────────┘  └────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2.1 Services

| Service | Language | Port | Role |
|---------|----------|------|------|
| Router | Go | 8081 | Web UI, LLM classification, routing, session, Temporal trigger |
| Account Agent | Go | 8082 | LLM agent (balance) + Skills APIs + Temporal worker |
| Transfer Agent | Python | 8087 | LLM agent with tools, multi-turn conversation |
| Temporal | Docker | 7233 | Workflow engine |

### 2.2 Agents

| Agent | Language | LLM | Multi-turn | Tools | Purpose |
|-------|----------|-----|------------|-------|---------|
| Account Agent | Go | gpt-4.1-nano | ❌ | ❌ | Balance queries |
| Transfer Agent | Python | gpt-4.1-nano | ✅ | ✅ | Transfer slot collection |

---

## 3. Router Service (Go)

### 3.1 Responsibilities

1. **Web UI**: Serve static HTML page for chat interface
2. **LLM Classification**: Classify intent using gpt-4.1-nano
3. **Routing Decision**: Route to appropriate agent or Temporal
4. **Session Management**: Track multi-turn conversation state

### 3.2 Endpoints

#### GET /

Serves the static web UI (index.html).

#### POST /v1/chat

Main entry point for conversation (called by web UI via fetch).

**Request:**
```json
{
  "message": "What's my balance?",
  "user_id": "user123",
  "conversation_id": "conv456"
}
```

**Response:**
```json
{
  "response": "Your current balance is ฿5,000.00",
  "conversation_id": "conv456",
  "intent": "CHECK_BALANCE",
  "routing": "ACCOUNT_AGENT"
}
```

### 3.3 LLM Classification Prompt

```
You are an intent classifier for a banking assistant.

Classify the user message into one of these intents:
- CHECK_BALANCE: User wants to know their account balance
- TRANSFER_MONEY: User wants to send/transfer money to someone

Also extract any slots:
- amount: The transfer amount (number)
- payee: The recipient name or nickname (string)

User message: "{message}"

Respond in JSON:
{
  "intent": "CHECK_BALANCE" | "TRANSFER_MONEY",
  "slots": {
    "amount": <number or null>,
    "payee": <string or null>
  },
  "confidence": <0.0-1.0>
}
```

### 3.4 Session State (In-Memory)

```go
type Session struct {
    ConversationID  string
    UserID          string
    Intent          string
    CollectedSlots  map[string]interface{}
    WaitingAgent    string  // "transfer" if waiting for cold path response
    Status          string  // "idle", "collecting", "executing"
}
```

### 3.5 Routing Logic

```
if intent == CHECK_BALANCE:
    route to Account Agent → return response

if intent == TRANSFER_MONEY:
    if session.WaitingAgent == "transfer":
        route to Transfer Agent (continuation)
    elif slots_complete(amount, payee_id):
        trigger Temporal TransferWorkflow (hot path)
    else:
        route to Transfer Agent (cold path)
```

---

## 4. Account Agent (Go)

### 4.1 Responsibilities

1. **LLM Agent**: Handle CHECK_BALANCE queries with natural language response
2. **Skills APIs**: Provide banking operations for Transfer Agent tools
3. **Temporal Worker**: Execute TransferWorkflow activities

### 4.2 LLM Agent Endpoint

#### POST /v1/agent/query

Simple LLM response for balance queries. No tools, no multi-turn.

**Request:**
```json
{
  "query": "What's my balance?",
  "user_id": "user123"
}
```

**Response:**
```json
{
  "response": "Your current balance is ฿5,000.00",
  "agent": "account"
}
```

**Implementation:**
1. Fetch balance from in-memory mock data
2. Call LLM with balance in prompt
3. Return LLM-generated natural response

**LLM Prompt:**
```
You are a helpful banking assistant.

User asked: "{query}"
Account balance: ฿{balance}

Respond naturally and concisely.
```

### 4.3 Skills APIs

These endpoints are called by Transfer Agent as tools.

#### GET /v1/skills/balance

**Query params:** `user_id`

**Response:**
```json
{
  "account_id": "default",
  "available_balance": 5000.00,
  "currency": "THB"
}
```

#### GET /v1/skills/limits

**Query params:** `user_id`

**Response:**
```json
{
  "daily_limit": 50000.00,
  "used_today": 0.00,
  "remaining": 50000.00
}
```

#### POST /v1/skills/payee/resolve

**Request:**
```json
{
  "user_id": "user123",
  "query": "mom"
}
```

**Response (resolved):**
```json
{
  "resolved": true,
  "payee": {
    "payee_id": "P001",
    "name": "Mom",
    "account_number": "****1234",
    "bank_name": "Bangkok Bank"
  }
}
```

**Response (not found):**
```json
{
  "resolved": false,
  "message": "No payee found matching 'xyz'"
}
```

#### POST /v1/skills/transfer/execute

**Request:**
```json
{
  "user_id": "user123",
  "payee_id": "P001",
  "amount": 500.00,
  "idempotency_key": "turn_789"
}
```

**Response:**
```json
{
  "transaction_id": "TXN123",
  "status": "completed",
  "amount": 500.00,
  "payee_name": "Mom",
  "remaining_balance": 4500.00
}
```

### 4.4 Mock Data

```go
var mockAccounts = map[string]*Account{
    "default": {Balance: 5000.00, Currency: "THB"},
}

var mockPayees = map[string]*Payee{
    "P001": {ID: "P001", Name: "Mom", Nickname: "mom", Account: "1234567890"},
    "P002": {ID: "P002", Name: "Dad", Nickname: "dad", Account: "0987654321"},
    "P003": {ID: "P003", Name: "John Smith", Account: "5555555555"},
}

var mockLimits = map[string]*Limit{
    "user123": {DailyLimit: 50000.00, UsedToday: 0.00},
}
```

### 4.5 Temporal Worker

The Account Agent runs a Temporal worker that executes TransferWorkflow.

**Workflow:** `TransferWorkflow`
**Task Queue:** `transfer-queue`

**Activities:**
- `CheckBalanceActivity`: Call /v1/skills/balance
- `CheckLimitsActivity`: Call /v1/skills/limits
- `ExecuteTransferActivity`: Call /v1/skills/transfer/execute

---

## 5. Transfer Agent (Python)

### 5.1 Responsibilities

1. **Multi-turn Conversation**: Collect missing slots across turns
2. **Tool Calling**: Use ReAct pattern with LLM function calling
3. **Handoff**: Return READY_FOR_HOT_PATH when slots complete

### 5.2 Endpoint

#### POST /v1/agent/query

**Request:**
```json
{
  "query": "Send 500 baht to mom",
  "user_id": "user123",
  "conversation_id": "conv456",
  "session": {
    "intent": "TRANSFER_MONEY",
    "collected_slots": {"amount": 500},
    "missing_fields": ["payee_id"]
  }
}
```

**Response (ASK_USER):**
```json
{
  "action": "ASK_USER",
  "message": "I found multiple payees named 'John'. Which one?",
  "missing_fields": ["payee_id"],
  "updated_slots": {"amount": 500}
}
```

**Response (READY_FOR_HOT_PATH):**
```json
{
  "action": "READY_FOR_HOT_PATH",
  "message": "Ready to transfer ฿500 to Mom",
  "hot_path_command": {
    "intent": "TRANSFER_MONEY",
    "slots": {
      "amount": 500,
      "payee_id": "P001",
      "payee_name": "Mom"
    }
  }
}
```

### 5.3 Agent Actions

| Action | Meaning |
|--------|---------|
| `ASK_USER` | Need more info, continue multi-turn |
| `READY_FOR_HOT_PATH` | All slots collected, execute via Temporal |
| `FINAL_RESPONSE` | Conversation complete (error or info) |

### 5.4 Tools

The Transfer Agent has access to these tools (calls Account Agent Skills APIs):

| Tool | Endpoint | Purpose |
|------|----------|---------|
| `resolve_payee` | POST /v1/skills/payee/resolve | Look up payee by name/nickname |
| `get_balance` | GET /v1/skills/balance | Check if sufficient funds |
| `get_limits` | GET /v1/skills/limits | Check transfer limits |

### 5.5 System Prompt

```
You are a money transfer assistant. Your job is to collect information needed for a transfer.

Required information:
- amount: How much to transfer (positive number)
- payee: Who to send money to (must be resolved to payee_id)

Instructions:
1. Extract amount and payee from user message
2. Use resolve_payee tool to validate the recipient
3. If payee not found, ask user for a valid name
4. If multiple matches, ask user to clarify
5. Once you have amount AND resolved payee_id, confirm and signal ready

Be concise and friendly.
```

### 5.6 ReAct Loop

```python
for iteration in range(max_iterations):
    response = llm.chat_with_tools(messages, tools)

    if response.tool_calls:
        for tool_call in response.tool_calls:
            result = execute_tool(tool_call)
            messages.append(tool_result_message)
            extract_slots_from_result(result, collected_slots)
    else:
        break  # LLM done reasoning

return build_response(collected_slots)
```

### 5.7 Slot Extraction

When `resolve_payee` returns `resolved: true`:
- Extract `payee_id` from `payee.payee_id`
- Extract `payee_name` from `payee.name`

### 5.8 Handoff Condition

```python
def is_ready_for_handoff(slots):
    return (
        slots.get("amount") is not None and
        slots.get("payee_id") is not None
    )
```

---

## 6. Temporal Workflow

### 6.1 TransferWorkflow

Triggered by Router when Transfer Agent returns `READY_FOR_HOT_PATH`.

**Input:**
```json
{
  "user_id": "user123",
  "amount": 500.00,
  "payee_id": "P001",
  "idempotency_key": "turn_789"
}
```

**Steps:**
1. `CheckBalanceActivity` - Verify sufficient funds
2. `CheckLimitsActivity` - Verify within daily limits
3. `ExecuteTransferActivity` - Execute the transfer

**Output:**
```json
{
  "success": true,
  "transaction_id": "TXN123",
  "message": "Successfully transferred ฿500 to Mom"
}
```

### 6.2 Workflow Definition (Go)

```go
func TransferWorkflow(ctx workflow.Context, input TransferInput) (*TransferOutput, error) {
    // Step 1: Check balance
    var balance BalanceResult
    err := workflow.ExecuteActivity(ctx, CheckBalanceActivity, input.UserID).Get(ctx, &balance)
    if err != nil || balance.Available < input.Amount {
        return &TransferOutput{Success: false, Message: "Insufficient funds"}, nil
    }

    // Step 2: Check limits
    var limits LimitsResult
    err = workflow.ExecuteActivity(ctx, CheckLimitsActivity, input.UserID, input.Amount).Get(ctx, &limits)
    if err != nil || limits.WouldExceed {
        return &TransferOutput{Success: false, Message: "Exceeds daily limit"}, nil
    }

    // Step 3: Execute transfer
    var result TransferResult
    err = workflow.ExecuteActivity(ctx, ExecuteTransferActivity, ExecuteInput{
        UserID:         input.UserID,
        PayeeID:        input.PayeeID,
        Amount:         input.Amount,
        IdempotencyKey: input.IdempotencyKey,
    }).Get(ctx, &result)

    if err != nil {
        return &TransferOutput{Success: false, Message: err.Error()}, nil
    }

    return &TransferOutput{
        Success:       true,
        TransactionID: result.TransactionID,
        Message:       fmt.Sprintf("Successfully transferred ฿%.2f to %s", input.Amount, result.PayeeName),
    }, nil
}
```

---

## 7. Conversation Flows

### 7.1 Check Balance (Single Turn)

```
User: "What's my balance?"

1. CLI → Router: POST /v1/chat {message: "What's my balance?", user_id: "user123"}
2. Router → OpenAI: Classify intent
3. OpenAI → Router: {intent: "CHECK_BALANCE"}
4. Router → Account Agent: POST /v1/agent/query {query: "What's my balance?"}
5. Account Agent: Fetch mock balance (฿5,000)
6. Account Agent → OpenAI: Generate response
7. OpenAI → Account Agent: "Your current balance is ฿5,000.00"
8. Account Agent → Router: {response: "Your current balance is ฿5,000.00"}
9. Router → CLI: Display response

CLI Output: "Your current balance is ฿5,000.00"
```

### 7.2 Transfer Money (Multi-Turn)

```
=== Turn 1 ===
User: "I want to send money"

1. Router classifies: TRANSFER_MONEY, slots={}
2. Router: Missing amount, payee → COLD_PATH
3. Router → Transfer Agent: POST /v1/agent/query
4. Transfer Agent → Router: {action: "ASK_USER", message: "How much would you like to transfer?"}
5. Router: Save session {WaitingAgent: "transfer", CollectedSlots: {}}

CLI Output: "How much would you like to transfer?"

=== Turn 2 ===
User: "500 baht to mom"

1. Router: Session shows WaitingAgent="transfer"
2. Router → Transfer Agent: POST /v1/agent/query {session: {collected_slots: {}}}
3. Transfer Agent: Extract amount=500, payee="mom"
4. Transfer Agent → Account Agent: POST /v1/skills/payee/resolve {query: "mom"}
5. Account Agent → Transfer Agent: {resolved: true, payee: {payee_id: "P001", name: "Mom"}}
6. Transfer Agent: slots complete {amount: 500, payee_id: "P001"}
7. Transfer Agent → Router: {action: "READY_FOR_HOT_PATH", hot_path_command: {...}}
8. Router: Trigger Temporal TransferWorkflow
9. Temporal: CheckBalance → CheckLimits → ExecuteTransfer
10. Router → CLI: "Successfully transferred ฿500 to Mom"

CLI Output: "Successfully transferred ฿500 to Mom"
```

### 7.3 Transfer with Clarification

```
=== Turn 1 ===
User: "Transfer 1000 to John"

1. Router → Transfer Agent
2. Transfer Agent → resolve_payee("John")
3. Account Agent: Multiple matches [John Smith, John Doe]
4. Transfer Agent → Router: {action: "ASK_USER", message: "Which John?"}

CLI Output: "I found multiple people named John. Did you mean John Smith or John Doe?"

=== Turn 2 ===
User: "John Smith"

1. Router → Transfer Agent (continuation)
2. Transfer Agent → resolve_payee("John Smith")
3. Account Agent: {resolved: true, payee_id: "P003"}
4. Transfer Agent: {action: "READY_FOR_HOT_PATH"}
5. Router → Temporal → Execute

CLI Output: "Successfully transferred ฿1,000 to John Smith"
```

---

## 8. Configuration

### 8.1 config.yaml

```yaml
llm:
  provider: openai
  model: gpt-4.1-nano
  temperature: 0.3

services:
  router:
    port: 8081
  account_agent:
    port: 8082
  transfer_agent:
    port: 8087
  temporal:
    host: localhost:7233
    task_queue: transfer-queue

intents:
  - name: CHECK_BALANCE
    route_to: account_agent
  - name: TRANSFER_MONEY
    required_slots:
      - amount
      - payee_id
    cold_path_agent: transfer_agent
    hot_path_workflow: TransferWorkflow
```

### 8.2 tools.yaml

```yaml
tools:
  resolve_payee:
    description: "Resolve a payee by name or nickname"
    endpoint: http://localhost:8082/v1/skills/payee/resolve
    method: POST
    parameters:
      query:
        type: string
        description: "Payee name or nickname"
        required: true

  get_balance:
    description: "Get account balance"
    endpoint: http://localhost:8082/v1/skills/balance
    method: GET
    parameters:
      user_id:
        type: string
        required: true

  get_limits:
    description: "Get transfer limits"
    endpoint: http://localhost:8082/v1/skills/limits
    method: GET
    parameters:
      user_id:
        type: string
        required: true
```

---

## 9. Project Structure

```
agentic-example/
├── README.md
├── Makefile
├── docker-compose.yaml
├── config.yaml
├── tools.yaml
│
├── router/                     # Go
│   ├── main.go                 # HTTP server + static file serving
│   ├── classifier.go           # LLM intent classification
│   ├── session.go              # In-memory session state
│   ├── routing.go              # Routing logic
│   ├── static/
│   │   └── index.html          # Web UI (single page chat)
│   └── go.mod
│
├── account-agent/              # Go
│   ├── main.go                 # HTTP server
│   ├── agent.go                # LLM agent handler
│   ├── skills.go               # Skills API handlers
│   ├── mock_data.go            # In-memory mock data
│   ├── worker.go               # Temporal worker
│   ├── workflow.go             # TransferWorkflow
│   ├── activities.go           # Temporal activities
│   └── go.mod
│
└── transfer-agent/             # Python
    ├── main.py                 # FastAPI server
    ├── agent.py                # ReAct agent logic
    ├── session.py              # Session context handling
    ├── tools.py                # Tool execution
    └── requirements.txt
```

---

## 10. Running the Example

### 10.1 Prerequisites

- Go 1.21+
- Python 3.11+
- Docker (for Temporal)
- OpenAI API key

### 10.2 Start Services

```bash
# Terminal 1: Start Temporal
docker compose up temporal

# Terminal 2: Start Account Agent
cd account-agent && go run .

# Terminal 3: Start Transfer Agent
cd transfer-agent && pip install -r requirements.txt && python main.py

# Terminal 4: Start Router (serves web UI)
cd router && OPENAI_API_KEY=xxx go run .
```

### 10.3 Access the Web UI

Open your browser and navigate to:

```
http://localhost:8081
```

### 10.4 Example Session

The web interface shows a chat-style conversation:

```
┌─────────────────────────────────────────────────────────────┐
│  🏦 Banking Assistant                                       │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  You: What's my balance?                                    │
│  Bot: Your current balance is ฿5,000.00                     │
│                                                             │
│  You: Transfer 500 to mom                                   │
│  Bot: Ready to transfer ฿500 to Mom. Processing...          │
│  Bot: ✅ Successfully transferred ฿500 to Mom (TXN123)      │
│                                                             │
│  You: Send money to John                                    │
│  Bot: How much would you like to transfer to John?          │
│                                                             │
│  You: 1000                                                  │
│  Bot: I found multiple people named John. Did you mean:     │
│       1. John Smith                                         │
│       2. John Doe                                           │
│                                                             │
│  You: John Smith                                            │
│  Bot: ✅ Successfully transferred ฿1,000 to John Smith      │
│       (TXN124)                                              │
│                                                             │
├─────────────────────────────────────────────────────────────┤
│  [Type your message...                        ] [Send]      │
└─────────────────────────────────────────────────────────────┘
```

---

## 11. Web UI (index.html)

A simple single-page HTML file with embedded CSS and JavaScript:

### 11.1 Features

- Chat-style interface with message bubbles
- Input field with send button
- Maintains `conversation_id` in JavaScript for multi-turn sessions
- Uses `fetch()` API to call `/v1/chat`
- Shows loading indicator while waiting for response

### 11.2 Implementation Sketch

```html
<!DOCTYPE html>
<html>
<head>
    <title>Banking Assistant</title>
    <style>
        body { font-family: sans-serif; max-width: 600px; margin: 0 auto; }
        #chat { height: 400px; overflow-y: auto; border: 1px solid #ccc; padding: 10px; }
        .user { text-align: right; color: blue; }
        .bot { text-align: left; color: green; }
        #input { width: 80%; padding: 10px; }
        #send { padding: 10px 20px; }
    </style>
</head>
<body>
    <h1>🏦 Banking Assistant</h1>
    <div id="chat"></div>
    <input id="input" placeholder="Type your message..." />
    <button id="send">Send</button>

    <script>
        const conversationId = crypto.randomUUID();
        const userId = 'user123';

        async function sendMessage() {
            const input = document.getElementById('input');
            const message = input.value.trim();
            if (!message) return;

            appendMessage('user', message);
            input.value = '';

            const response = await fetch('/v1/chat', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    message,
                    user_id: userId,
                    conversation_id: conversationId
                })
            });

            const data = await response.json();
            appendMessage('bot', data.response);
        }

        function appendMessage(role, text) {
            const chat = document.getElementById('chat');
            const div = document.createElement('div');
            div.className = role;
            div.textContent = (role === 'user' ? 'You: ' : 'Bot: ') + text;
            chat.appendChild(div);
            chat.scrollTop = chat.scrollHeight;
        }

        document.getElementById('send').onclick = sendMessage;
        document.getElementById('input').onkeypress = (e) => {
            if (e.key === 'Enter') sendMessage();
        };
    </script>
</body>
</html>
```

---

## 12. Teaching Points

| Concept | Where to Find |
|---------|---------------|
| LLM Intent Classification | `router/classifier.go` |
| Tri-Cognitive Routing | `router/routing.go` |
| Multi-turn Session State | `router/session.go` |
| Simple LLM Agent (no tools) | `account-agent/agent.go` |
| ReAct Pattern with Tools | `transfer-agent/agent.py` |
| Tool Calling | `transfer-agent/tools.py` |
| Cold-to-Hot Handoff | `router/routing.go` + `transfer-agent/agent.py` |
| Temporal Workflows | `account-agent/workflow.go` |
| Idempotency | `account-agent/activities.go` |
| Web UI + Fetch API | `router/static/index.html` |

