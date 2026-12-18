package events

import "testing"

func TestFilterSubjectFromEventType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		eventType      string
		merchantScoped bool
		want           string
		wantErr        bool
	}{
		{
			name:      "merchant created platform",
			eventType: "merchants.merchant.created",
			want:      "merchants.merchant.*.created",
		},
		{
			name:           "order placed merchant scoped",
			eventType:      "orders.order.placed",
			merchantScoped: true,
			want:           "orders.*.order.*.placed",
		},
		{
			name:      "too few segments",
			eventType: "orders.placed",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := FilterSubjectFromEventType(tt.eventType, tt.merchantScoped)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("FilterSubjectFromEventType: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
