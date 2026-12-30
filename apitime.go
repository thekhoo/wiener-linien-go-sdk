package wienerlinien

import (
	"encoding/json"
	"fmt"
	"time"
)

// apiTimeLayout matches the API's timestamps. Their offset has no colon (+0100).
const apiTimeLayout = "2006-01-02T15:04:05.000-0700"

// APITime is a timestamp in the API's format, which time.Time cannot decode.
type APITime struct{ time.Time }

// UnmarshalJSON decodes a timestamp such as "2026-12-30T23:01:32.000+0100".
func (t *APITime) UnmarshalJSON(data []byte) error {
	var timestamp string
	if err := json.Unmarshal(data, &timestamp); err != nil {
		return fmt.Errorf("decode time: %w", err)
	}
	parsedTime, err := time.Parse(apiTimeLayout, timestamp)
	if err != nil {
		return fmt.Errorf("parse time: %w", err)
	}
	t.Time = parsedTime
	return nil
}
