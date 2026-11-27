# ADR 0001: Freeze the AgentRuntime contract and Go package boundaries

- Status: Accepted for Phase 0
- Date: 2026-11-27

## Context

The product is moving from a DeepSeek Harness plugin to a standalone Go
application. The migration plan requires the first phase to freeze the
`AgentRuntime` boundary before domain migration begins, so that a CLI-backed
runtime and a later native agent loop can be exchanged without changing the
domain or its callers.

The existing TypeScript implementation depends on a large harness API. Copying
that surface into Go would couple the product to one vendor and make the second
implementation a rewrite rather than a substitution.

## Decision

1. Use the top-level packages `core`, `store`, `sources`, `runtime`, `host`, and
   `cmd/superagent`. `core` owns pure domain logic and must not import outer
   layers or agent-runtime packages.
2. Define `runtime.AgentRuntime` with five semantic operations: `Ensure`,
   `Deliver`, `Cancel`, `WhenIdle`, and `Subscribe`. The contract contains no
   vendor names or CLI arguments.
3. Model sessions with `SessionSpec` so the required session ID and role remain
   explicit while creation also receives the workspace directory and title that
   every adapter needs.
4. Require at-most-once input delivery per session and request ID. The adapter
   must persist acceptance before returning success.
5. Keep delivery modes semantic: queue for the next turn, steer into the current
   turn, and inject into history without waking the session.
6. Expose a live per-session event stream for turn start, turn end, input read,
   and failure. Do not expose claimed input as read and do not make event replay
   part of the Phase 0 contract.
7. Keep tool callbacks, prompts, models, permissions, background settling,
   compaction, and sandboxing outside `AgentRuntime`. They belong to the adapter
   or host until a second implementation creates a demonstrated shared need.
8. Use standard-library CI checks only: formatting, `go vet`, a dependency
   boundary check for `core`, and `go test`. Do not make CI depend on a globally
   installed lint binary.

The detailed contract and DSH mapping are in
[`docs/agent-runtime.md`](../agent-runtime.md).

## Consequences

- Phase 1 can translate `src/core/*` without importing runtime or CLI code.
- Phase 2 can implement a CLI adapter by satisfying five methods and translating
  events, rather than reimplementing the harness surface in the domain.
- The runtime adapter carries the vendor-specific complexity. That complexity is
  visible at one boundary and testable with a fake implementation.
- Live-only events require deterministic restart reconciliation from persisted
  domain and session state. This is already required by the existing restart
  semantics.
- If later evidence shows that background jobs, compaction, or tool transport
  must be part of the shared runtime contract, the change needs a new ADR rather
  than an opportunistic interface extension.

## Review checklist

- The contract expresses domain needs without naming an agent product or CLI.
- Every document-level capability appears in `AgentRuntime`.
- Input read means entered model history, not merely claimed.
- Delivery is idempotent and durable.
- Domain code is not required to understand prompts, tools, models, sandboxes,
  or background processes.
- `core` has no outer-layer imports.
