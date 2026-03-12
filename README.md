# Agentic Banking Assistant - Tri-Cognitive Architecture Demo

A teaching example demonstrating a **tri-cognitive architecture** for an AI-powered banking assistant with three microservices and Temporal workflow orchestration.

## 🏗️ Architecture Overview

```
┌──────────────────────────────────────────────────────────────────────────┐
│                      Web Browser (localhost:8081)                        │
│                                   │                                      │
│                                   ▼                                      │
│  ┌────────────────────────────────────────────────────────────────────┐  │
│  │                    ROUTER (Go) :8081                               │  │
│  │  • Serves Web UI (index.html)                                      │  │
│  │  • LLM Intent Classification (gpt-4.1-nano)                        │  │
│  │  • Session Management (in-memory)                                  │  │
│  │  • Routes to: Account Agent | Transfer Agent | Temporal            │  │
│  └────────────────────────────────────────────────────────────────────┘  │
│           │                    │                         │               │
│    CHECK_BALANCE      TRANSFER (slots)          TRANSFER (ready)         │
│           │                    │                         │               │
│           ▼                    ▼                         ▼               │
│  ┌─────────────────┐  ┌──────────────────┐  ┌────────────────────────┐  │
│  │ Account Agent   │  │ Transfer Agent   │  │ Temporal Workflow      │  │
│  │ (Go) :8082      │  │ (Python) :8087   │  │ + Account Agent Worker │  │
│  │                 │  │                  │  │                        │  │
│  │ • LLM Response  │  │ • Multi-turn     │  │ • CheckBalance         │  │
│  │ • Balance Query │  │ • Tool Calling   │  │ • CheckLimits          │  │
│  │ • Skills APIs   │◄─┤ • Slot Collection│  │ • ExecuteTransfer      │  │
│  │ • Temporal      │  │ • list_payees    │  │ • Idempotency          │  │
│  │   Worker        │  │ • resolve_payee  │  │                        │  │
│  └─────────────────┘  └──────────────────┘  └────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
                    ┌──────────────────────────────┐
                    │  Temporal (Docker) :8233     │
                    │  • Workflow Engine           │
                    │  • PostgreSQL :8235          │
                    │  • Web UI :8234              │
                    └──────────────────────────────┘
```

## 🎯 Key Concepts

### **Tri-Cognitive Architecture**
- **Router**: Intent classification and routing logic
- **Cold Path**: Multi-turn LLM conversations for slot collection (Transfer Agent)
- **Hot Path**: Transactional workflows via Temporal (Money transfers)

### **Agent Communication**
- **Router → Account Agent**: Simple balance queries (single-turn)
- **Router → Transfer Agent**: Multi-turn conversation to collect transfer details
- **Transfer Agent → Account Agent**: Tool calls to Skills APIs (list_payees, resolve_payee, get_balance, get_limits)
- **Router → Temporal**: Trigger TransferWorkflow when all slots collected

## 🚀 Quick Start

### Prerequisites
- **Go** 1.21+ (for Router and Account Agent)
- **Python** 3.9+ (for Transfer Agent)
- **Docker** & Docker Compose (for Temporal)
- **OpenAI API Key** (optional, has fallback logic)

### 1. Set OpenAI API Key (Optional)
```bash
export OPENAI_API_KEY="your-api-key-here"
```

### 2. Start Temporal
```bash
make temporal
# Or: docker-compose up -d
```

### 3. Install Dependencies
```bash
make deps
# Or manually:
# cd account-agent && go mod tidy
# cd router && go mod tidy
# cd transfer-agent && pip install -r requirements.txt
```

### 4. Start Services (3 separate terminals)

**Terminal 1 - Account Agent:**
```bash
make dev-account
# Or: cd account-agent && go run .
```

**Terminal 2 - Transfer Agent:**
```bash
make dev-transfer
# Or: cd transfer-agent && python3 main.py
```

**Terminal 3 - Router:**
```bash
make dev-router
# Or: cd router && go run .
```

### 5. Open Web UI
Navigate to: **http://localhost:8081**

## 📝 Usage Examples

### Check Balance
```
User: "What's my balance?"
Agent: "Your current balance is ฿5,000.00"
```

### Transfer Money (with payee list)
```
User: "I want to transfer money"
Agent: "How much would you like to transfer?"
User: "100 baht"
Agent: "Who would you like to send money to? Available payees: Mom, Dad, John Smith"
User: "Send to Mom"
Agent: "✅ Successfully transferred ฿100.00 to Mom (Transaction ID: TXN1001)"
```

### Transfer Money (direct)
```
User: "Send 200 baht to John Smith"
Agent: "✅ Successfully transferred ฿200.00 to John Smith (Transaction ID: TXN1002)"
```

## 🛠️ Services & Ports

| Service | Port | URL | Purpose |
|---------|------|-----|---------|
| Router (Web UI) | 8081 | http://localhost:8081 | Chat interface |
| Account Agent | 8082 | http://localhost:8082 | Balance queries + Skills APIs |
| Transfer Agent | 8087 | http://localhost:8087 | Multi-turn transfer conversations |
| Temporal gRPC | 8233 | localhost:8233 | Workflow engine |
| Temporal Web UI | 8234 | http://localhost:8234 | Workflow monitoring |
| PostgreSQL | 8235 | localhost:8235 | Temporal database |

## 🧪 Available Payees

The system comes with 3 pre-configured payees:

| Name | Nickname | Account | Bank |
|------|----------|---------|------|
| Mom | mom | ****7890 | Bangkok Bank |
| Dad | dad | ****4321 | Kasikorn Bank |
| John Smith | john | ****5555 | SCB |

You can reference payees by:
- Full name: "John Smith"
- Nickname: "john", "mom", "dad"
- Partial match: "smith"

## 🔧 Technical Details

### Router (Go)
- **File**: `router/main.go`, `router/classifier.go`, `router/routing.go`, `router/session.go`
- **Responsibilities**:
  - Serve static web UI
  - Classify user intent using LLM
  - Manage session state (conversation history, collected slots)
  - Route to appropriate agent or trigger Temporal workflow

### Account Agent (Go)
- **Files**: `account-agent/main.go`, `account-agent/agent.go`, `account-agent/skills.go`, `account-agent/workflow.go`
- **Responsibilities**:
  - **LLM Agent**: Handle balance queries with natural language responses
  - **Skills APIs**: Provide banking operations for Transfer Agent tools
    - `GET /v1/skills/balance` - Get account balance
    - `GET /v1/skills/limits` - Get transfer limits
    - `GET /v1/skills/payee/list` - List all available payees
    - `POST /v1/skills/payee/resolve` - Resolve payee by name/nickname
    - `POST /v1/skills/transfer/execute` - Execute transfer (called by Temporal)
  - **Temporal Worker**: Execute TransferWorkflow activities

### Transfer Agent (Python)
- **Files**: `transfer-agent/main.py`, `transfer-agent/agent.py`, `transfer-agent/tools.py`
- **Responsibilities**:
  - Multi-turn conversation using ReAct pattern
  - Collect required slots: `amount`, `payee_id`
  - Tool calling to Account Agent Skills APIs
  - Signal when ready for hot path (Temporal workflow)

### Temporal Workflow
- **File**: `account-agent/workflow.go`, `account-agent/activities.go`
- **TransferWorkflow Steps**:
  1. `CheckBalanceActivity` - Verify sufficient funds
  2. `CheckLimitsActivity` - Verify within daily limits
  3. `ExecuteTransferActivity` - Perform transfer with idempotency

## 📊 Data Flow Examples

### Example 1: Check Balance (Simple)
```
1. User → Router: "What's my balance?"
2. Router → Classifier (LLM): Classify intent
3. Classifier → Router: Intent = CHECK_BALANCE
4. Router → Account Agent: /v1/agent/query
5. Account Agent → LLM: Generate response with balance
6. Account Agent → Router: "Your current balance is ฿5,000.00"
7. Router → User: Display response
```

### Example 2: Transfer Money (Multi-turn)
```
1. User → Router: "Transfer money"
2. Router → Classifier: Intent = TRANSFER_MONEY
3. Router → Transfer Agent: /v1/agent/query (slots: {})
4. Transfer Agent → User: "How much would you like to transfer?"

5. User → Router: "100 baht"
6. Router → Transfer Agent: /v1/agent/query (slots: {amount: 100})
7. Transfer Agent → Account Agent: list_payees tool call
8. Transfer Agent → User: "Who would you like to send money to? Available payees: Mom, Dad, John Smith"

9. User → Router: "Send to Mom"
10. Router → Transfer Agent: /v1/agent/query (slots: {amount: 100})
11. Transfer Agent → Account Agent: resolve_payee("mom") tool call
12. Transfer Agent → Router: Action = READY_FOR_HOT_PATH, slots: {amount: 100, payee_id: "P001"}
13. Router → Temporal: Start TransferWorkflow
14. Temporal → Account Agent Worker: Execute activities
15. Router → User: "✅ Successfully transferred ฿100.00 to Mom"
```

## 🧩 Agent Prompts

### Router Classifier Prompt
```
You are an intent classifier for a banking assistant.

Classify the user message into one of these intents:
- CHECK_BALANCE: User wants to know their account balance
- TRANSFER_MONEY: User wants to send/transfer money to someone

Also extract any slots:
- amount: The transfer amount (number)
- payee: The recipient name or nickname (string)
```

### Transfer Agent System Prompt
```
You are a money transfer assistant. Your job is to collect information needed for a transfer.

Required information:
- amount: How much to transfer (positive number)
- payee: Who to send money to (must be resolved to payee_id using the resolve_payee tool)

Instructions:
1. Extract amount and payee from user message
2. If the user hasn't specified a recipient, use the list_payees tool to show available payees
3. If the user specifies a payee name, use resolve_payee tool to validate the recipient
4. If payee not found, ask user for a valid name or show the list of available payees
5. Once you have amount AND resolved payee_id, signal that you're ready
```

### Account Agent Prompt (Balance Query)
```
You are a helpful banking assistant.

User asked: "{query}"
Account balance: ฿{balance}

Respond naturally and concisely.
```

## 🛑 Stopping Services

### Stop All Services
```bash
# Stop application services (Ctrl+C in each terminal)
# Or kill processes

# Stop Temporal
make temporal-stop
# Or: docker-compose down
```

### Clean Everything
```bash
make clean
# Stops Temporal and removes volumes
```

## 📚 Project Structure

```
agentic3/
├── README.md                    # This file
├── SPEC.md                      # Detailed specification
├── Makefile                     # Build and run commands
├── docker-compose.yaml          # Temporal infrastructure
│
├── router/                      # Router Service (Go)
│   ├── main.go                  # HTTP server + chat endpoint
│   ├── classifier.go            # LLM intent classification
│   ├── routing.go               # Routing logic
│   ├── session.go               # Session management
│   └── static/
│       └── index.html           # Web UI
│
├── account-agent/               # Account Agent (Go)
│   ├── main.go                  # HTTP server
│   ├── agent.go                 # LLM agent for balance queries
│   ├── skills.go                # Skills API handlers
│   ├── mock_data.go             # In-memory data store
│   ├── workflow.go              # Temporal workflow definition
│   ├── activities.go            # Temporal activities
│   └── worker.go                # Temporal worker
│
└── transfer-agent/              # Transfer Agent (Python)
    ├── main.py                  # FastAPI server
    ├── agent.py                 # ReAct agent with tool calling
    ├── tools.py                 # Tool definitions and execution
    └── requirements.txt         # Python dependencies
```

## 🎓 Learning Objectives

This example demonstrates:

1. **Tri-Cognitive Architecture**: Router → Cold Path (multi-turn) → Hot Path (transactional)
2. **Multi-turn Conversations**: Slot collection with state management
3. **Agent-to-Agent Communication**: HTTP-based microservices
4. **Tool Calling**: LLM using external APIs (ReAct pattern)
5. **Workflow Orchestration**: Temporal for reliable transactional operations
6. **Idempotency**: Safe retry of transfer operations
7. **Polyglot Microservices**: Go + Python working together

## 🐛 Troubleshooting

### Services won't start
- Check if ports 8081, 8082, 8087, 8233, 8234, 8235 are available
- Ensure Docker is running for Temporal
- Check Go and Python versions

### OpenAI API errors
- The system has fallback logic if no API key is set
- Set `OPENAI_API_KEY` environment variable for full LLM functionality

### Temporal connection errors
- Ensure Temporal is running: `docker ps | grep temporal`
- Check Temporal UI at http://localhost:8234

### Transfer not completing
- Check all three services are running
- View Temporal UI to see workflow execution
- Check terminal logs for errors

## 📖 Additional Resources

- **SPEC.md**: Detailed technical specification
- **Temporal UI**: http://localhost:8234 - Monitor workflow executions
- **Temporal Docs**: https://docs.temporal.io/

## 📄 License

This is a teaching example for educational purposes.

---

**Built with**: Go, Python, Temporal, OpenAI GPT-4.1-nano


