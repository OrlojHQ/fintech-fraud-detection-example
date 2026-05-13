# Fintech fraud detection example

## What this is for

This bundle demonstrates a **production-realistic payment fraud detection pipeline** built on Orloj. A payment gateway sends real-time transaction events via webhook. Before any LLM sees the data, a **ContextAdapter** backed by an **in-process WASM sanitizer** masks card numbers, strips CVV codes, and redacts PII which allows raw PCI data to never leave the host. The sanitized transaction flows through a multi-agent graph that triages risk, fans out to parallel specialist analysts for high-risk transactions, synthesizes a fraud verdict, and gates block decisions behind a **human compliance review**.

The example showcases 12 distinct Orloj features in one coherent scenario: ContextAdapter, WASM tools, conditional edge routing, structured output, fan-out/fan-in, human review checkpoints, Memory, enrichment tools, fallback model routing, TaskWebhook with inline task templates, and AgentPolicy.

## Who it is for

- **Fintech and payments teams** evaluating Orloj for fraud operations.
- **Platform engineers** building agent systems that handle sensitive data and need PCI-compliant pre-processing.
- Anyone who wants to see how Orloj's features compose in a non-trivial, domain-realistic scenario.

## What you get

A self-contained directory with 7 agents, an AgentSystem with conditional routing and fan-out/fan-in, a ContextAdapter backed by a WASM sanitizer (Go source included), two enrichment tools, a Memory resource, two model endpoints with fallback, governance policy, webhook ingestion, and a sample task for local testing.

## Topology

```mermaid
flowchart TD
    WH["TaskWebhook (inline template)"]
    CA["ContextAdapter (pci-sanitizer)"]
    MEM[("Memory (tx-history)")]
    GEOIP["Tool: geo-ip-lookup"]
    WL["Tool: watchlist-check"]

    TRIAGE["triage-agent"]

    VEL["velocity-analyst"]
    GEO["geo-risk-analyst"]
    PATTERN["pattern-analyst"]

    VERDICT["verdict-agent"]

    ACTIONREV["action-reviewed-agent"]
    ACTIONAUTO["action-auto-agent"]

    WH -->|"raw input"| CA
    CA -->|"sanitized input"| TRIAGE

    TRIAGE -.-> MEM
    VEL -.-> MEM
    GEO -.-> GEOIP
    PATTERN -.-> WL

    TRIAGE -->|"$.risk_level = high"| VEL
    TRIAGE -->|"$.risk_level = high"| GEO
    TRIAGE -->|"$.risk_level = high"| PATTERN
    TRIAGE -->|"$.risk_level = low"| ACTIONAUTO

    VEL --> VERDICT
    GEO --> VERDICT
    PATTERN --> VERDICT

    VERDICT -->|"$.recommendation = block / flag_for_review"| ACTIONREV
    VERDICT -->|"$.recommendation = allow"| ACTIONAUTO

    ACTIONREV -.-|"human review gate"| ACTIONREV
```

### Flow

1. **Webhook ingestion**: `TaskWebhook` receives HMAC-signed transaction events. Idempotency uses `transaction_id` from the JSON body.
2. **Context adaptation**: The WASM sanitizer masks card numbers (keep last 4), strips CVV, and redacts cardholder PII. Data never leaves the process. `on_error: reject` fails the task if sanitization breaks.
3. **Triage**: Queries transaction history from Memory, assesses risk as `low` or `high` via structured output.
4. **Conditional routing**: Low-risk transactions fast-path to auto-approve. High-risk fans out to three parallel analysts.
5. **Parallel deep analysis**:

- **Velocity analyst**: queries Memory for transaction frequency and amount patterns.
- **Geo-risk analyst**: calls the geo-IP tool for location consistency and impossible travel.
- **Pattern analyst**: calls the watchlist tool for sanctions/BIN checks and fraud typology matching.

1. **Verdict**: Joins all three analyst outputs (`wait_for_all`), synthesizes a fraud score and recommendation (`allow`, `flag_for_review`, `block`).
2. **Conditional review**: `block`/`flag_for_review` routes to the reviewed action path (human compliance gate). `allow` routes to auto-approve.
3. **Action**: Formats the gateway response (approve, decline, hold).

## Orloj features demonstrated

| Feature                 | How it is used                                                                   |
| ----------------------- | -------------------------------------------------------------------------------- |
| **ContextAdapter**      | PCI sanitization before any agent sees raw card data                             |
| **WASM tool**           | In-process sanitizer via wazero; data never leaves the host                      |
| **Conditional routing** | `output_json_path` on `$.risk_level` and `$.recommendation`                      |
| **Structured output**   | `output_schema` on triage and verdict agents                                     |
| **Fan-out / fan-in**    | Three parallel analysts with `wait_for_all` join                                 |
| **Human review**        | `TaskApproval` checkpoint on flagged transactions only                           |
| **Memory**              | Vector-backed transaction history across tasks                                   |
| **Enrichment tools**    | HTTP tools for geo-IP and watchlist lookups                                      |
| **Fallback models**     | `fallback_model_refs` cascading Anthropic to OpenAI                              |
| **TaskWebhook**         | HMAC-signed event ingestion with inline task template and body-based idempotency |
| **AgentPolicy**         | Token budget and model allowlist for the system                                  |
| **Agent Evaluation**    | Golden dataset, exact-match regression, LLM-judge quality scoring, model A/B     |

## Files in this folder

| File                           | Resource                                                       |
| ------------------------------ | -------------------------------------------------------------- |
| `model-endpoint.yaml`          | Primary model (Anthropic Claude)                               |
| `model-endpoint-fallback.yaml` | Fallback model (OpenAI GPT-5.4-mini)                           |
| `secret-anthropic.yaml`        | Anthropic API key (edit before apply)                          |
| `secret-openai.yaml`           | OpenAI API key (edit before apply, optional for fallback)      |
| `secret-webhook.yaml`          | HMAC signing key (edit before apply)                           |
| `memory.yaml`                  | Transaction history (in-memory for demo)                       |
| `context-adapter.yaml`         | ContextAdapter `uc-fraud-pci-sanitizer`                        |
| `tool-pci-sanitizer.yaml`      | WASM sanitizer tool manifest                                   |
| `tool-pci-sanitizer/`          | Go source, Makefile, and pre-built `.wasm`                     |
| `tool-geo-ip-lookup.yaml`      | HTTP geo-IP lookup tool (placeholder endpoint)                 |
| `tool-watchlist-check.yaml`    | HTTP watchlist check tool (placeholder endpoint)               |
| `policies/system-policy.yaml`  | System-wide governance (model whitelist, overall token cap)    |
| `policies/triage-budget.yaml`  | Per-agent token budget for triage                              |
| `policies/analyst-budget.yaml` | Per-agent token budget for the 3 analysts                      |
| `policies/verdict-budget.yaml` | Per-agent token budget for verdict                             |
| `policies/action-budget.yaml`  | Per-agent token budget for action agents                       |
| `agents/*.yaml`                | 7 agents (triage, 3 analysts, verdict, 2 action)               |
| `agent-system.yaml`            | AgentSystem `uc-fraud-system` with full graph                  |
| `task-webhook.yaml`            | TaskWebhook `uc-fraud-payment-event` with inline task template |
| `task.yaml`                    | Sample runnable task for local testing                         |
| `test-transactions.json`       | 10 test transactions covering all graph paths                  |
| `evals/dataset-fraud-golden.yaml` | EvalDataset with 10 golden samples                         |
| `evals/eval-run-exact.yaml`   | EvalRun with `exact_match` regression scoring                  |
| `evals/eval-run-llm-judge.yaml` | EvalRun with `llm_judge` quality scoring                     |
| `evals/eval-run-compare-openai.yaml` | EvalRun for Anthropic vs OpenAI A/B comparison        |

## Prerequisites

- Orloj CLI (`orlojctl`) [Install](docs.orloj.dev/getting-started/install)
- Anthropic API key (required). OpenAI API key (optional, for fallback).

## Quick start (local demo)

### 1. Start Orloj with docker compose

```bash
make up
```

### 2. Set your API keys

Edit `secret-anthropic.yaml` (required) and `secret-openai.yaml` (optional, for fallback) with your actual keys.

### 3. Apply all resources

```bash
orlojctl apply -f ./orloj
```

### 4. Run the sample task

The sample task includes a realistic high-risk transaction (large international purchase, Tor exit node IP, German electronics merchant):

```bash
orlojctl apply -f ./orloj/tasks/task.yaml --run
```

### 5. Watch execution

```bash
orlojctl get tasks
orlojctl trace task uc-fraud-sample-task
orlojctl logs task/uc-fraud-sample-task
```

Or open the web console at [http://127.0.0.1:8080/](http://127.0.0.1:8080/) to see the graph execution, trace events, and (if the transaction is flagged) the pending compliance review.

## Test data

`test-transactions.json` contains 10 transactions covering every path through the graph:

| Txn | Scenario                                         | Expected path                                    |
| --- | ------------------------------------------------ | ------------------------------------------------ |
| 001 | Small domestic coffee                            | low → auto-approve                               |
| 002 | Moderate grocery, same card                      | low → auto-approve                               |
| 003 | Same card, large international, Tor IP           | high → analysts → flag_for_review → human review |
| 004 | Same card, third country in 18 min               | high → analysts → block → human review           |
| 005 | Tiny amount, money transfer MCC, datacenter IP   | high → analysts → block (card testing)           |
| 006 | Same card as 005, second probe 30s later         | high → analysts → block (card testing)           |
| 007 | Large wire, consistent geography, business hours | high → analysts → allow → auto-approve           |
| 008 | Normal purchase (friendly fraud setup)           | low → auto-approve                               |
| 009 | EU card at UK retailer, residential IP           | low → auto-approve (or borderline high → allow)  |
| 010 | Known card, new email, VPN IP (account takeover) | high → analysts → block → human review           |

Run them individually with `orlojctl run`, or iterate with `jq`:

```bash
for tx in $(jq -c '.[]' orloj/test-transactions.json); do
  args=$(echo "$tx" | jq -r 'to_entries | map(select(.key | startswith("_") | not)) | map("\(.key)=\(.value)") | join(" ")')
  eval "orlojctl run --system uc-fraud-system $args"
  sleep 2
done
```

## Multi-transaction escalation demo

Memory carries state across tasks. Run these three transactions in sequence to see risk scores escalate as the card builds history:

```bash
# Transaction 1: Normal domestic purchase — should score low, auto-approve
orlojctl run --system uc-fraud-system \
  transaction_id=txn_demo_001 \
  card_number="4532015112830366" \
  cvv="847" \
  cardholder_name="Jane Doe" \
  email="jane.doe@example.com" \
  amount="42.50" \
  currency="USD" \
  merchant_name="Corner Coffee" \
  merchant_category_code="5814" \
  merchant_country="US" \
  ip_address="73.162.45.89" \
  timestamp="2026-04-28T14:00:00Z"

# Transaction 2: Same card, larger amount, different country — risk increases
orlojctl run --system uc-fraud-system \
  transaction_id=txn_demo_002 \
  card_number="4532015112830366" \
  cvv="847" \
  cardholder_name="Jane Doe" \
  email="jane.doe@example.com" \
  amount="1899.00" \
  currency="EUR" \
  merchant_name="ElectroMart GmbH" \
  merchant_category_code="5732" \
  merchant_country="DE" \
  ip_address="185.220.101.34" \
  timestamp="2026-04-28T14:15:00Z"

# Transaction 3: Same card again, high amount, third country in 15 min
orlojctl run --system uc-fraud-system \
  transaction_id=txn_demo_003 \
  card_number="4532015112830366" \
  cvv="847" \
  cardholder_name="Jane Doe" \
  email="jane.doe@example.com" \
  amount="4999.00" \
  currency="GBP" \
  merchant_name="LuxWatch Ltd" \
  merchant_category_code="5944" \
  merchant_country="GB" \
  ip_address="91.198.174.192" \
  timestamp="2026-04-28T14:30:00Z"
```

Expected behavior:

- **txn_demo_001**: Triage scores low → fast-path auto-approve
- **txn_demo_002**: Triage scores high (cross-border, large amount) → parallel analysis → verdict likely `flag_for_review` or `allow`
- **txn_demo_003**: Triage scores high (velocity spike + impossible travel across 3 countries in 30 min) → parallel analysis → verdict likely `block` → human review fires

## ContextAdapter and WASM sanitizer

The ContextAdapter (`uc-fraud-pci-sanitizer`) references the WASM tool `uc-fraud-pci-sanitizer-tool`. The WASM module runs in-process via wazero — raw card data physically cannot leave the Orloj worker.

The sanitizer:

- Masks card numbers: `4532015112830366` → `**** **** **** 0366`
- Strips CVV/CVC/security codes entirely
- Redacts cardholder name: `Jane Doe` → `[REDACTED]`
- Redacts email: `jane.doe@example.com` → `j***@example.com`
- Redacts phone numbers: `+1-555-0142` → `[REDACTED]`
- Passes all other fields through unchanged

If sanitization fails for any reason, `on_error: reject` causes the task to fail immediately rather than leaking raw PCI data to agents.

### Rebuilding the WASM module

A pre-built `pci_sanitizer.wasm` is included. To rebuild after modifying the Go source:

```bash
cd ./orloj/tool-pci-sanitizer
make build        # uses GOOS=wasip1 GOARCH=wasm go build
# or
make build-tinygo # uses tinygo for a smaller binary
```

## Enrichment tools

The geo-IP and watchlist tools point at placeholder endpoints (`https://geo-ip.internal/lookup`, `https://watchlist.internal/check`). In production, swap these to your actual providers:

| Tool                       | Production providers                                                      |
| -------------------------- | ------------------------------------------------------------------------- |
| `uc-fraud-geo-ip-lookup`   | MaxMind GeoIP, ipinfo.io, IP2Location                                     |
| `uc-fraud-watchlist-check` | Dow Jones Risk & Compliance, Refinitiv World-Check, internal BIN database |

## Human review

Only transactions where the verdict agent recommends `block` or `flag_for_review` pause for human review. The compliance officer can:

- **Approve**: the action agent formats a decline/hold response
- **Deny**: overrides the verdict (e.g., false positive on a legitimate wire)
- **Request changes**: sends the verdict back for re-evaluation (up to 2 cycles)

Low-risk and analyst-cleared transactions flow through automatically without human involvement.

```bash
# List pending approvals
orlojctl get task-approvals

# Approve a flagged transaction
orlojctl approve task-approval <approval-name> --decided-by compliance-officer
```

## Evaluation

The `orloj/evals/` directory contains a golden dataset and eval run manifests for measuring pipeline quality and comparing model performance using Orloj's built-in evaluation framework.

### Golden dataset

`dataset-fraud-golden.yaml` defines 10 samples derived from `test-transactions.json`. Each sample feeds a transaction through the full agent system and asserts on the final `$.decision` field (`approve`, `decline`, or `hold`). Two ambiguous cases (cross-border Tor purchase, borderline EU/UK transaction) use per-sample `llm_judge` scoring with rubrics instead of binary exact-match.

### Running evaluations

```bash
# Apply the golden dataset
orlojctl apply -f ./orloj/evals/dataset-fraud-golden.yaml

# Regression check — did the pipeline produce the expected decision?
orlojctl apply -f ./orloj/evals/eval-run-exact.yaml --run

# Quality check — LLM judge scores decision, reason_code, and message quality
orlojctl apply -f ./orloj/evals/eval-run-llm-judge.yaml --run

# Model A/B — swap triage + verdict to OpenAI and compare against Anthropic baseline
orlojctl apply -f ./orloj/evals/eval-run-compare-openai.yaml --run
```

### Comparing models

After both the LLM-judge run and the OpenAI comparison run complete:

```bash
orlojctl eval compare uc-fraud-eval-llm-judge uc-fraud-eval-openai
```

This shows side-by-side pass rate, mean score, token usage, and latency for Anthropic vs OpenAI on the same golden dataset.

### Inspecting results

```bash
orlojctl eval list                                    # All runs
orlojctl eval get uc-fraud-eval-exact -o yaml         # Full detail
orlojctl eval export uc-fraud-eval-llm-judge --format csv  # Export for dashboards
```

## Cleanup

```bash
orlojctl delete task uc-fraud-sample-task
orlojctl delete agentsystem uc-fraud-system
orlojctl delete contextadapter uc-fraud-pci-sanitizer
```

Or delete all resources and volumes:

```bash
docker compose down -v
```

## Related

- [Orloj Docs](https://docs.orloj.dev)
- [Orloj Repository](https://github.com/orlojhq/orloj)
