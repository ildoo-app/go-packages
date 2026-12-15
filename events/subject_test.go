package events

import "testing"

func TestSubjectFromEventType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		eventType string
		entityID  string
		want      string
		wantErr   bool
	}{
		{
			name:      "merchant created",
			eventType: "merchants.merchant.created",
			entityID:  "01abc",
			want:      "merchants.merchant.01abc.created",
		},
		{
			name:      "order placed",
			eventType: "orders.order.placed",
			entityID:  "01order",
			want:      "orders.order.01order.placed",
		},
		{
			name:      "too few segments",
			eventType: "orders.placed",
			entityID:  "01order",
			wantErr:   true,
		},
		{
			name:      "empty entity id",
			eventType: "orders.order.placed",
			entityID:  "",
			wantErr:   true,
		},
		{
			name:      "entity id with dot",
			eventType: "orders.order.placed",
			entityID:  "bad.id",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := subjectFromEventType(tt.eventType, tt.entityID)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("subjectFromEventType: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
