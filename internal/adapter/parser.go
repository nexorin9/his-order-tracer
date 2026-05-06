package adapter

import (
	"his-order-tracer/pkg/models"
)

// Parser interface for parsing HIS operation logs
type Parser interface {
	Parse(filePath string) ([]*models.OperationLog, error)
	ParseLine(line string) (*models.OperationLog, error)
}
