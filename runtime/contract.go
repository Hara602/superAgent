package runtime

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// SessionID identifies a persistent agent session.
//
// IDs are created and owned by the orchestrator. They are opaque to the runtime.
type SessionID string

// RequestID is the idempotency key for one logical input.
//
// A repeated delivery with the same session and request ID must not produce a
// second message in the session's history or wake the session twice.
type RequestID string

// Role selects the semantic capabilities assigned to a session.
type Role string

const (
	// RoleOrchestrator is the main session that evaluates, routes, and
	// coordinates work. It is long-lived.
	RoleOrchestrator Role = "orchestrator"

	// RoleWorker executes one Ticket assignment in its own workspace. Worker
	// sessions are persistent even though their assignments are short-lived.
	RoleWorker Role = "worker"
)

// SessionSpec describes a session that must exist.
//
// WorkspaceDir is the working directory the runtime exposes to the agent.
// Title is user-visible session metadata and may be empty.
type SessionSpec struct {
	ID           SessionID
	Role         Role
	WorkspaceDir string
	Title        string
}

// Validate reports whether the spec contains the fields required by every
// runtime adapter.
func (spec SessionSpec) Validate() error {
	if strings.TrimSpace(string(spec.ID)) == "" {
		return fmt.Errorf("runtime: session ID is required")
	}
	if err := spec.Role.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(spec.WorkspaceDir) == "" {
		return fmt.Errorf("runtime: workspace directory is required for session %q", spec.ID)
	}
	return nil
}

// Validate reports whether the role is defined by this contract.
func (role Role) Validate() error {
	switch role {
	case RoleOrchestrator, RoleWorker:
		return nil
	default:
		return fmt.Errorf("runtime: unknown session role %q", role)
	}
}

// DeliveryKind selects when and how an input reaches a session.
type DeliveryKind string

const (
	// DeliveryQueue supplies input for the next turn. If the session is idle,
	// the input starts a turn.
	DeliveryQueue DeliveryKind = "queue"

	// DeliverySteer supplies input to the current turn at its next step. If the
	// session is idle, the input starts a turn.
	DeliverySteer DeliveryKind = "steer"

	// DeliveryInject records input in the session history without waking it.
	// Inject is used for notices that must be visible to a later turn.
	DeliveryInject DeliveryKind = "inject"
)

// DeliveryMode is the complete delivery instruction for one input.
//
// NoticeLabel is required for DeliveryInject and must be empty for the other
// kinds. It is a short user-visible summary; the injected text remains Text.
type DeliveryMode struct {
	Kind        DeliveryKind
	NoticeLabel string
}

// QueueMode returns the mode for input that belongs to the next turn.
func QueueMode() DeliveryMode {
	return DeliveryMode{Kind: DeliveryQueue}
}

// SteerMode returns the mode for input that should reach the current turn at
// its next step.
func SteerMode() DeliveryMode {
	return DeliveryMode{Kind: DeliverySteer}
}

// InjectMode returns the mode for a notice that becomes visible without waking
// the session.
func InjectMode(label string) DeliveryMode {
	return DeliveryMode{Kind: DeliveryInject, NoticeLabel: label}
}

// Validate reports whether the mode is internally consistent.
func (mode DeliveryMode) Validate() error {
	switch mode.Kind {
	case DeliveryQueue, DeliverySteer:
		if mode.NoticeLabel != "" {
			return fmt.Errorf("runtime: notice label is only valid for inject delivery")
		}
		return nil
	case DeliveryInject:
		if strings.TrimSpace(mode.NoticeLabel) == "" {
			return fmt.Errorf("runtime: inject delivery requires a notice label")
		}
		return nil
	default:
		return fmt.Errorf("runtime: unknown delivery kind %q", mode.Kind)
	}
}

// CancelOptions controls what happens to inputs that have not yet been read.
type CancelOptions struct {
	// KeepPendingInputs retains queued inputs for a later delivery or recovery.
	// When false, the adapter may discard them.
	KeepPendingInputs bool
}

// EventKind identifies a semantic change in a session.
type EventKind string

const (
	// EventTurnStarted reports that the runtime started a model turn.
	EventTurnStarted EventKind = "turn.started"

	// EventTurnEnded reports that the runtime's turn stopped running. It is a
	// runtime-level signal: background jobs or subagents may still be active,
	// and the host may delay the domain's turn-end fact until they settle.
	EventTurnEnded EventKind = "turn.ended"

	// EventInputRead reports that the inputs identified by RequestIDs entered
	// the session history and can be read by the model.
	//
	// An input that was claimed but cancelled before entering history is not
	// read and must not produce this event.
	EventInputRead EventKind = "input.read"

	// EventFailed reports that the runtime could not start or complete work.
	// Err contains the adapter's report.
	EventFailed EventKind = "failed"
)

// Event is one live session event.
//
// RequestIDs is populated only for EventInputRead. Err is populated only for
// EventFailed. At is the adapter's event time when available.
type Event struct {
	SessionID  SessionID
	Kind       EventKind
	At         time.Time
	RequestIDs []RequestID
	Err        error
}

// AgentRuntime is the complete agent-runtime dependency of the orchestrator.
//
// Every method is safe for concurrent use. Blocking methods observe their
// context. Implementations must be idempotent for Ensure, Deliver, and Cancel
// in the ways documented on the interface.
type AgentRuntime interface {
	// Ensure creates the described session if it does not exist and returns the
	// existing session unchanged otherwise.
	//
	// The adapter owns runtime-specific setup such as model selection, prompts,
	// tools, skills, permissions, and workspace preparation. Ensure returns only
	// after the session is ready to receive input.
	Ensure(ctx context.Context, spec SessionSpec) error

	// Deliver makes one logical input available to an existing session.
	//
	// Delivery is at-most-once per (session ID, request ID): a repeated call
	// succeeds without duplicating history or waking the session. The adapter
	// must make the accepted input durable before reporting success.
	Deliver(ctx context.Context, sessionID SessionID, requestID RequestID, text string, mode DeliveryMode) error

	// Cancel stops the session's active turn and is a no-op when the session is
	// idle. It does not delete the session, its history, or its workspace.
	//
	// Cancel is idempotent. It returns after cancellation has been requested;
	// callers that need the runtime to settle use WhenIdle.
	Cancel(ctx context.Context, sessionID SessionID, options CancelOptions) error

	// WhenIdle waits until no turn is running in the session.
	//
	// Pending inputs do not make a session busy: a session can be idle and still
	// have a queued input. WhenIdle does not wait for external background work.
	WhenIdle(ctx context.Context, sessionID SessionID) error

	// Subscribe returns a live, ordered stream of events for one session.
	//
	// The channel is closed when ctx is done or the runtime shuts down. Events
	// are not replayed; callers reconcile durable state after a restart. The
	// session must already exist.
	Subscribe(ctx context.Context, sessionID SessionID) (<-chan Event, error)
}
