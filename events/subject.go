package events

import (
	"fmt"
	"strings"
)

// subjectFromEventType builds {domain}.{entity}.{entity_id}.{action} from
// event_type {domain}.{entity}.{action}.
func subjectFromEventType(eventType, entityID string) (string, error) {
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

	action := parts[len(parts)-1]
	prefix := strings.Join(parts[:len(parts)-1], ".")
	return fmt.Sprintf("%s.%s.%s", prefix, entityID, action), nil
}
