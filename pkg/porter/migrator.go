package porter

import (
	"github.com/observability-porter/porter/internal/audit"
	"github.com/observability-porter/porter/internal/parser"
	"github.com/observability-porter/porter/internal/serializer"
	"github.com/observability-porter/porter/internal/transform"
)

type Migrator struct {
	parser      *parser.Parser
	irBuilder   *parser.IRBuilder
	transformer *transform.Transformer
	serializer  *serializer.Serializer
	auditLogger *audit.AuditLogger
}

type MigratorConfig struct {
	Mapping map[string]string
}

func NewMigrator(config MigratorConfig) *Migrator {
	auditLogger := audit.New()
	return &Migrator{
		parser:      parser.New(),
		irBuilder:   parser.NewIRBuilder(),
		transformer: transform.New(config.Mapping, auditLogger),
		serializer:  serializer.New(),
		auditLogger: auditLogger,
	}
}

func (m *Migrator) Migrate(input []byte) ([]byte, error) {
	dashboard, err := m.parser.Parse(input)
	if err != nil {
		return nil, err
	}

	ir, err := m.irBuilder.Build(dashboard)
	if err != nil {
		return nil, err
	}

	if err := m.transformer.Transform(ir); err != nil {
		return nil, err
	}

	return m.serializer.Serialize(ir)
}

func (m *Migrator) GetAuditLogger() *audit.AuditLogger {
	return m.auditLogger
}

func (m *Migrator) GetSchemaVersion() string {
	return m.parser.GetSchemaVersion()
}
