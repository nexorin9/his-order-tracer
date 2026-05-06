package diff

import (
	"fmt"
	"strings"
)

// Differ generates diffs between order versions
type Differ struct {
	colorEnabled bool
}

// NewDiffer creates a new Differ
func NewDiffer(colorEnabled bool) *Differ {
	return &Differ{colorEnabled: colorEnabled}
}

// GenerateDiff generates a unified diff from before and after content
func (d *Differ) GenerateDiff(before, after, orderID string) (*UnifiedDiff, error) {
	diff := &UnifiedDiff{
		Header: fmt.Sprintf("医嘱 %s 变更对比", orderID),
		Before: before,
		After:  after,
		Hunks:  make([]Hunk, 0),
	}

	// Parse fields from content
	beforeFields := d.parseFields(before)
	afterFields := d.parseFields(after)

	// Identify changed fields
	var changedFields []FieldDiff
	for field, newVal := range afterFields {
		oldVal, exists := beforeFields[field]
		if !exists || oldVal != newVal {
			changeType := "modified"
			if !exists {
				changeType = "added"
			} else if newVal == "" {
				changeType = "removed"
			}
			changedFields = append(changedFields, FieldDiff{
				FieldName:  field,
				OldValue:   oldVal,
				NewValue:   newVal,
				ChangeType: changeType,
			})
		}
	}

	// Create a hunk for all changes
	if len(changedFields) > 0 {
		hunk := Hunk{
			StartLine:    1,
			EndLine:      len(changedFields),
			BeforeLines: make([]string, 0),
			AfterLines:  make([]string, 0),
		}
		for _, cf := range changedFields {
			hunk.BeforeLines = append(hunk.BeforeLines, fmt.Sprintf("- %s: %s", cf.FieldName, cf.OldValue))
			hunk.AfterLines = append(hunk.AfterLines, fmt.Sprintf("+ %s: %s", cf.FieldName, cf.NewValue))
		}
		diff.Hunks = append(diff.Hunks, hunk)
	}

	return diff, nil
}

// parseFields extracts key-value fields from content string
func (d *Differ) parseFields(content string) map[string]string {
	fields := make(map[string]string)
	if content == "" {
		return fields
	}

	// Simple key=value parsing
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if idx := strings.Index(line, "="); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+1:])
			fields[key] = val
		}
	}
	return fields
}

// FormatOutput formats the diff for terminal or file output
func (d *Differ) FormatOutput(diff *UnifiedDiff) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s\n", diff.Header))
	sb.WriteString(fmt.Sprintf("%s\n", strings.Repeat("-", 60)))

	for _, hunk := range diff.Hunks {
		for _, line := range hunk.BeforeLines {
			if d.colorEnabled {
				sb.WriteString(fmt.Sprintf("%s%s%s\n", ColorRed, line, ColorReset))
			} else {
				sb.WriteString(line + "\n")
			}
		}
		for _, line := range hunk.AfterLines {
			if d.colorEnabled {
				sb.WriteString(fmt.Sprintf("%s%s%s\n", ColorGreen, line, ColorReset))
			} else {
				sb.WriteString(line + "\n")
			}
		}
	}

	return sb.String()
}