package events

import (
	"fmt"
	"strings"
)

// subjectFromEventType builds the NATS subject from event_type
// {domain}.{entity}.{action}:
//   - with merchant: {domain}.{merchant_id}.{entity}.{entity_id}.{action}
//   - platform-level: {domain}.{entity}.{entity_id}.{action}
func subjectFromEventType(eventType, entityID, merchantID string) (string, error) {
	parts := strings.Split(eventType, ".")
	if len(parts) < 3 {
		return "", fmt.Errorf("event type %q must be domain.entity.action", eventType)
	}
	for _, part := range parts {
		if part == "" {
			return "", fmt.Errorf("event type %q has an empty segment", eventType)
		}
	}
	if entityID == "" {
		return "", fmt.Errorf("entity id is required")
	}
	if strings.Contains(entityID, ".") {
		return "", fmt.Errorf("entity id %q must not contain dots", entityID)
	}
	if strings.Contains(merchantID, ".") {
		return "", fmt.Errorf("merchant id %q must not contain dots", merchantID)
	}

	domain := parts[0]
	entityAndAction := parts[1:]
	action := entityAndAction[len(entityAndAction)-1]
	entity := strings.Join(entityAndAction[:len(entityAndAction)-1], ".")

	if merchantID != "" {
		return fmt.Sprintf("%s.%s.%s.%s.%s", domain, merchantID, entity, entityID, action), nil
	}
	return fmt.Sprintf("%s.%s.%s.%s", domain, entity, entityID, action), nil
}
