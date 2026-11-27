# AgentRuntime contract

Status: frozen for Phase 1. Changes require a new ADR.

The Go definition lives in [`runtime/contract.go`](../runtime/contract.go).

## Purpose

`AgentRuntime` is the only agent-specific dependency the orchestrator needs.
It exposes persistent sessions, idempotent input delivery, cancellation,
idleness, and a live turn/input event stream. It does not name a CLI, model
provider, prompt format, tool transport, or sandbox implementation.

The host and domain remain responsible for:

- Tickets, Assignments, Inputs, Evals, routing, and authorization.
- Durable work queues, retries, and outbox receipts.
- Mapping runtime events into domain facts.
- Host restart recovery and reconciliation.

The runtime adapter is responsible for:

- Creating or resolving persistent sessions.
- Per-role model, prompt, tool, skill, and permission setup.
- Workspace selection and any runtime-specific preparation.
- Message deduplication and persistence before acknowledging delivery.
- Turn execution, cancellation, and event emission.

## Method mapping

The current TypeScript implementation is the reference for semantics, not an
API to copy.

| Go contract | Existing DSH behavior | Phase 0 decision |
| --- | --- | --- |
| `Ensure(ctx, SessionSpec)` | `Sessions.ensure(id, cwd, title, role)` resolves or creates a session, initializes the role model, decorates prompts/tools/skills, applies permissions, and renames it | `SessionSpec` keeps the document-level `sessionID` and `role` required fields and adds the workspace and title that every creation path needs. Ensure is idempotent. Runtime setup stays inside the adapter and is not exposed as contract methods |
| `Deliver(ctx, sessionID, requestID, text, mode)` | `Sessions.prompt` calls `AgentDelivery.send`; queue uses the next turn (`followup`), steer enters the current turn, and inject records a notice without waking the agent | Delivery is at-most-once per session and request ID. The adapter must flush or otherwise persist acceptance before returning nil. Queue, steer, and inject remain distinct semantics |
| `Cancel(ctx, sessionID, options)` | `agent.cancel(..., { keepInbox })` | Cancellation stops the active turn without deleting the session, history, or workspace. `KeepPendingInputs` preserves the existing `keepInbox` distinction. Cancel is idempotent |
| `WhenIdle(ctx, sessionID)` | `agent.whenIdle()` | Waits for the runtime's current turn to stop. It does not imply that inputs are absent or that background work outside the turn has settled |
| `Subscribe(ctx, sessionID)` | `agent/status`, `session/event`, and `agent/error` handlers on the Cordis context | A live, per-session, ordered channel. It is not a durable event log; callers reconcile persisted state after restart |

## Event mapping

| Contract event | DSH source | Domain meaning |
| --- | --- | --- |
| `EventTurnStarted` | `agent/status` changes to `running` | A turn began. Used to cancel stale background settling looks and to expose runtime activity |
| `EventTurnEnded` | `agent/status` changes to `idle` | The raw CLI turn ended. This is not automatically the domain's `turnEnded` fact: the host may wait for shell jobs and subagents before reporting it to the Engine |
| `EventInputRead` | A `session/event` of type `user/message` whose source belongs to superAgent | The `RequestIDs` carried by that message entered history. Claimed-but-cancelled input does not qualify. Maps to `Engine.inputsRead` |
| `EventFailed` | `agent/error` | The adapter reports a failed start or turn. The executor decides whether to retry or record a failed Report |

`agent/inbox/claimed` is deliberately not part of the contract. A claimed
message is not necessarily read: a step can be cancelled before it enters
history. Read is defined by `EventInputRead`, matching the domain rule in
`docs/003-execution.md`.

## Guarantees

- All blocking methods observe their context.
- `Ensure`, `Deliver`, and `Cancel` are idempotent.
- Session IDs and request IDs are opaque strings with no format defined by the
  contract.
- Delivery acceptance is durable; a successful `Deliver` will survive a process
  restart and will not be repeated for the same request ID.
- Events for a session are ordered. A subscription is live-only and closes when
  its context ends or the runtime shuts down.
- No method exposes a vendor name, CLI argument, model-provider detail, MCP
  tool shape, or sandbox policy.

## Deferred semantics

These behaviors are required by the product but are not part of this small
runtime contract. They stay in the adapter and host boundaries until evidence
shows that a second implementation needs a shared abstraction:

- MCP tools and worker report callbacks.
- Prompt, skill, model, and permission configuration.
- Shell-job and subagent settling after a raw turn ends.
- Background wake-ups and the 30-minute background limit.
- Compaction and transcript persistence.
- Worktree setup, restricted `PATH`, and container isolation.
- Durable event replay.

Deferring these does not make them optional product behavior. It keeps the
runtime contract focused on operations that both a CLI adapter and a future
native agent loop must implement.
