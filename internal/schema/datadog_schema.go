package schema

import (
	"encoding/json"
	"fmt"
)

func ValidateDatadogJSON(data []byte, version string) error {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	if _, ok := raw["title"]; !ok {
		return fmt.Errorf("missing required field: title")
	}

	widgets, ok := raw["widgets"]
	if !ok {
		return fmt.Errorf("missing required field: widgets")
	}

	widgetArr, ok := widgets.([]interface{})
	if !ok {
		return fmt.Errorf("widgets must be an array")
	}

	for i, w := range widgetArr {
		widget, ok := w.(map[string]interface{})
		if !ok {
			return fmt.Errorf("widget %d: invalid format", i)
		}
		if _, ok := widget["definition"]; !ok {
			return fmt.Errorf("widget %d: missing required field: definition", i)
		}
	}

	return nil
}

func ValidateGrafanaJSON(data []byte) error {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	if _, ok := raw["title"]; !ok {
		return fmt.Errorf("missing required field: title")
	}
	if _, ok := raw["schemaVersion"]; !ok {
		return fmt.Errorf("missing required field: schemaVersion")
	}

	return nil
}
