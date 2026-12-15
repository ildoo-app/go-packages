package events

import "testing"

func TestSubjectFromEventType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		eventType  string
		entityID   string
		merchantID string
		want       string
		wantErr    bool
	}{
		{
			name:       "merchant created",
			eventType:  "merchants.merchant.created",
			entityID:   "01abc",
			merchantID: "01abc",
			want:       "merchants.01abc.merchant.01abc.created",
		},
		{
			name:       "catalog product with merchant",
			eventType:  "catalog.product.created",
			entityID:   "01product",
			merchantID: "01merchant",
			want:       "catalog.01merchant.product.01product.created",
		},
		{
			name:      "platform event without merchant",
			eventType: "audits.entry.recorded",
			entityID:  "01entry",
			want:      "audits.entry.01entry.recorded",
		},
		{
			name:       "order placed",
			eventType:  "orders.order.placed",
			entityID:   "01order",
			merchantID: "01merchant",
			want:       "orders.01merchant.order.01order.placed",
		},
		{
			name:       "too few segments",
			eventType:  "orders.placed",
			entityID:   "01order",
			merchantID: "01merchant",
			wantErr:    true,
		},
		{
			name:       "empty entity id",
			eventType:  "orders.order.placed",
			entityID:   "",
			merchantID: "01merchant",
			wantErr:    true,
		},
		{
			name:       "entity id with dot",
			eventType:  "orders.order.placed",
			entityID:   "bad.id",
			merchantID: "01merchant",
			wantErr:    true,
		},
		{
			name:       "merchant id with dot",
			eventType:  "orders.order.placed",
			entityID:   "01order",
			merchantID: "bad.id",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := subjectFromEventType(tt.eventType, tt.entityID, tt.merchantID)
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
