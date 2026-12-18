package events

import (
	"fmt"
	"strings"
)

// FilterSubjectFromEventType builds a JetStream filter subject for an event_type
// by replacing the entity id token with *.
//
// Platform-level (no merchant): merchants.merchant.created → merchants.merchant.*.created
// Merchant-scoped: orders.order.placed → orders.*.order.*.placed
func FilterSubjectFromEventType(eventType string, merchantScoped bool) (string, error) {
	parts := strings.Split(eventType, ".")
	if len(parts) < 3 {
		return "", fmt.Errorf("event type %q must be domain.entity.action", eventType)
	}
	for _, part := range parts {
		if part == "" {
			return "", fmt.Errorf("event type %q has an empty segment", eventType)
		}
	}

	domain := parts[0]
	entityAndAction := parts[1:]
	action := entityAndAction[len(entityAndAction)-1]
	entity := strings.Join(entityAndAction[:len(entityAndAction)-1], ".")

	if merchantScoped {
		return fmt.Sprintf("%s.*.%s.*.%s", domain, entity, action), nil
	}
	return fmt.Sprintf("%s.%s.*.%s", domain, entity, action), nil
}
