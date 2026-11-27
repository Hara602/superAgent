package runtime

import (
	"context"
	"testing"
)

type fakeRuntime struct{}

var _ AgentRuntime = fakeRuntime{}

func (fakeRuntime) Ensure(context.Context, SessionSpec) error {
	return nil
}

func (fakeRuntime) Deliver(context.Context, SessionID, RequestID, string, DeliveryMode) error {
	return nil
}

func (fakeRuntime) Cancel(context.Context, SessionID, CancelOptions) error {
	return nil
}

func (fakeRuntime) WhenIdle(context.Context, SessionID) error {
	return nil
}

func (fakeRuntime) Subscribe(context.Context, SessionID) (<-chan Event, error) {
	events := make(chan Event)
	close(events)
	return events, nil
}

func TestSessionSpecValidate(t *testing.T) {
	tests := []struct {
		name    string
		spec    SessionSpec
		wantErr bool
	}{
		{
			name: "valid orchestrator",
			spec: SessionSpec{
				ID:           "orchestrator-1",
				Role:         RoleOrchestrator,
				WorkspaceDir: "/var/lib/superagent",
				Title:        "orchestrator",
			},
		},
		{
			name: "valid worker",
			spec: SessionSpec{
				ID:           "worker-ticket-1",
				Role:         RoleWorker,
				WorkspaceDir: "/var/lib/superagent/work/ticket-1",
			},
		},
		{
			name: "missing ID",
			spec: SessionSpec{
				Role:         RoleWorker,
				WorkspaceDir: "/tmp/worker",
			},
			wantErr: true,
		},
		{
			name: "unknown role",
			spec: SessionSpec{
				ID:           "worker-ticket-1",
				Role:         "reviewer",
				WorkspaceDir: "/tmp/worker",
			},
			wantErr: true,
		},
		{
			name: "missing workspace",
			spec: SessionSpec{
				ID:   "worker-ticket-1",
				Role: RoleWorker,
			},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.spec.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestDeliveryModeValidate(t *testing.T) {
	tests := []struct {
		name    string
		mode    DeliveryMode
		wantErr bool
	}{
		{name: "queue", mode: QueueMode()},
		{name: "steer", mode: SteerMode()},
		{name: "inject", mode: InjectMode("Background job ended")},
		{name: "zero value", mode: DeliveryMode{}, wantErr: true},
		{
			name:    "queue with notice label",
			mode:    DeliveryMode{Kind: DeliveryQueue, NoticeLabel: "notice"},
			wantErr: true,
		},
		{
			name:    "inject without label",
			mode:    DeliveryMode{Kind: DeliveryInject},
			wantErr: true,
		},
		{
			name:    "inject with blank label",
			mode:    DeliveryMode{Kind: DeliveryInject, NoticeLabel: "  "},
			wantErr: true,
		},
		{
			name:    "unknown kind",
			mode:    DeliveryMode{Kind: "later"},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.mode.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
