# superAgent

superAgent is the standalone Go product being migrated from the
`dsh-superagent-prototype` TypeScript plugin.

The product is being built phase by phase. The current repository contains the
Phase 0 skeleton:

- package boundaries for `core`, `store`, `sources`, `runtime`, `host`, and `cmd`;
- the frozen `AgentRuntime` semantic contract;
- the mapping from that contract to the existing DSH runtime behavior;
- a CI baseline for formatting, vetting, dependency boundaries, and tests.

## Layout

| Path | Responsibility |
| --- | --- |
| `core` | Pure domain logic; it must not import outer layers or agent runtimes |
| `store` | SQLite persistence and transactional state access |
| `sources` | GitHub, Feishu, and other input/output integrations |
| `runtime` | The agent runtime contract and its adapters |
| `host` | HTTP, MCP, panel, and process-level hosting |
| `cmd/superagent` | The product executable |

## Development

```sh
make check
```

See `docs/agent-runtime.md` for the runtime contract and
`docs/adr/0001-phase-0-contract-freeze.md` for the Phase 0 decisions.
