package parser

import (
	"encoding/json"
	"fmt"

	"github.com/observability-porter/porter/internal/schema"
)

type Parser struct {
	schemaVersion string
}

func New() *Parser {
	return &Parser{}
}

func (p *Parser) Parse(input []byte) (*DatadogDashboard, error) {
	if err := p.detectVersion(input); err != nil {
		return nil, fmt.Errorf("version detection failed: %w", err)
	}

	if err := p.validate(input); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	var dashboard DatadogDashboard
	if err := json.Unmarshal(input, &dashboard); err != nil {
		return nil, fmt.Errorf("json unmarshal failed: %w", err)
	}

	return &dashboard, nil
}

func (p *Parser) Validate(input []byte) error {
	return p.validate(input)
}

func (p *Parser) detectVersion(input []byte) error {
	var raw map[string]interface{}
	if err := json.Unmarshal(input, &raw); err != nil {
		return fmt.Errorf("invalid json: %w", err)
	}

	if _, ok := raw["title"]; !ok {
		return fmt.Errorf("missing required field: title")
	}
	if _, ok := raw["widgets"]; !ok {
		return fmt.Errorf("missing required field: widgets")
	}

	if version, ok := raw["schema_version"]; ok {
		switch v := version.(type) {
		case string:
			p.schemaVersion = v
		case float64:
			p.schemaVersion = fmt.Sprintf("%d", int(v))
		default:
			p.schemaVersion = "2"
		}
	} else {
		p.schemaVersion = "2"
	}

	return nil
}

func (p *Parser) validate(input []byte) error {
	switch p.schemaVersion {
	case "2":
		return schema.ValidateDatadogJSON(input, "2")
	case "3":
		return schema.ValidateDatadogJSON(input, "3")
	default:
		return schema.ValidateDatadogJSON(input, "2")
	}
}

func (p *Parser) GetSchemaVersion() string {
	return p.schemaVersion
}
