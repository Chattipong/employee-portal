package domain

import "time"

const (
	EventProfileUpdated  = "EmployeeProfileUpdated"
	EventUserEmailChange = "UserEmailChanged"
)

type FieldChange struct {
	Field    string `json:"field"`
	OldValue string `json:"old_value"`
	NewValue string `json:"new_value"`
}

// Event is stored in the outbox and later published to Kafka.
type Event struct {
	ID         string        `json:"event_id"`
	Type       string        `json:"event_type"`
	EmployeeID string        `json:"employee_id"`
	ChangedBy  string        `json:"changed_by"`
	OccurredAt time.Time     `json:"occurred_at"`
	Changes    []FieldChange `json:"changes"`
}
