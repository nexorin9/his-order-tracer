// Package diff provides diff generation and visualization
package diff

import "his-order-tracer/pkg/models"

// DiffFormat defines the output format
type DiffFormat string

const (
	FormatUnified DiffFormat = "unified"
	FormatTree   DiffFormat = "tree"
	FormatField  DiffFormat = "field"
)

// UnifiedDiff represents a unified diff output
type UnifiedDiff struct {
	Header  string
	Before  string
	After   string
	Hunks   []Hunk
}

// Hunk represents a hunk in unified diff
type Hunk struct {
	StartLine    int
	EndLine      int
	BeforeLines  []string
	AfterLines   []string
}

// TreeViewDiff represents a tree view of version branches
type TreeViewDiff struct {
	Root      *models.VersionNode
	Branches  [][]*models.VersionNode
}

// FieldDiff represents field-level differences
type FieldDiff struct {
	FieldName string
	OldValue  string
	NewValue  string
	ChangeType string
}

// Color scheme constants
const (
	ColorReset  = "\033[0m"
	ColorGreen  = "\033[32m"
	ColorRed    = "\033[31m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorBold   = "\033[1m"
)