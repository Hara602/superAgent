// Package runtime defines the boundary between superAgent and an agent
// implementation.
//
// The contract is intentionally semantic: it names sessions, input delivery,
// cancellation, idleness, and turn/input events, never a particular agent
// product or command-line tool. Concrete adapters live behind AgentRuntime.
package runtime
