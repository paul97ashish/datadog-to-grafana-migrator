package schema

import (
	"testing"
)

func TestValidateDatadogJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		version string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid v2 dashboard",
			input:   `{"title": "Test", "widgets": [{"id": 1, "definition": {}}]}`,
			version: "2",
			wantErr: false,
		},
		{
			name:    "valid v3 dashboard",
			input:   `{"title": "Test", "widgets": [{"id": 1, "definition": {}}]}`,
			version: "3",
			wantErr: false,
		},
		{
			name:    "missing title",
			input:   `{"widgets": []}`,
			version: "2",
			wantErr: true,
			errMsg:  "missing required field: title",
		},
		{
			name:    "missing widgets",
			input:   `{"title": "Test"}`,
			version: "2",
			wantErr: true,
			errMsg:  "missing required field: widgets",
		},
		{
			name:    "invalid JSON",
			input:   `{not valid json}`,
			version: "2",
			wantErr: true,
			errMsg:  "invalid JSON",
		},
		{
			name:    "widgets not an array",
			input:   `{"title": "Test", "widgets": "not an array"}`,
			version: "2",
			wantErr: true,
			errMsg:  "widgets must be an array",
		},
		{
			name:    "widget missing definition",
			input:   `{"title": "Test", "widgets": [{"id": 1}]}`,
			version: "2",
			wantErr: true,
			errMsg:  "missing required field: definition",
		},
		{
			name:    "empty widgets array",
			input:   `{"title": "Test", "widgets": []}`,
			version: "2",
			wantErr: false,
		},
		{
			name:    "multiple valid widgets",
			input:   `{"title": "Test", "widgets": [{"id": 1, "definition": {}}, {"id": 2, "definition": {}}]}`,
			version: "2",
			wantErr: false,
		},
		{
			name:    "widget not an object",
			input:   `{"title": "Test", "widgets": ["not an object"]}`,
			version: "2",
			wantErr: true,
			errMsg:  "invalid format",
		},
		{
			name:    "unknown version defaults to v2",
			input:   `{"title": "Test", "widgets": [{"id": 1, "definition": {}}]}`,
			version: "99",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDatadogJSON([]byte(tt.input), tt.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateDatadogJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" && err != nil {
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
			}
		})
	}
}

func TestValidateGrafanaJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid grafana dashboard",
			input:   `{"title": "Test", "schemaVersion": 40}`,
			wantErr: false,
		},
		{
			name:    "missing title",
			input:   `{"schemaVersion": 40}`,
			wantErr: true,
			errMsg:  "missing required field: title",
		},
		{
			name:    "missing schemaVersion",
			input:   `{"title": "Test"}`,
			wantErr: true,
			errMsg:  "missing required field: schemaVersion",
		},
		{
			name:    "invalid JSON",
			input:   `{invalid}`,
			wantErr: true,
			errMsg:  "invalid JSON",
		},
		{
			name:    "empty object",
			input:   `{}`,
			wantErr: true,
			errMsg:  "missing required field: title",
		},
		{
			name:    "full dashboard",
			input:   `{"title": "Test", "schemaVersion": 40, "panels": [], "time": {"from": "now-1h", "to": "now"}}`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGrafanaJSON([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateGrafanaJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" && err != nil {
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr))
}

func containsAt(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
