package diff

import (
	"fmt"
	"strings"

	"his-order-tracer/pkg/models"
)

// VersionDiff generates diffs between versions
type VersionDiff struct {
	differ *Differ
}

// NewVersionDiff creates a new VersionDiff
func NewVersionDiff(colorEnabled bool) *VersionDiff {
	return &VersionDiff{
		differ: NewDiffer(colorEnabled),
	}
}

// CompareTwoVersions compares two version nodes
func (v *VersionDiff) CompareTwoVersions(v1, v2 *models.VersionNode) (string, error) {
	// Get the node IDs for lookup
	v1ID := fmt.Sprintf("%s-v%d", v1.OrderID, v1.Version)
	v2ID := fmt.Sprintf("%s-v%d", v2.OrderID, v2.Version)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("版本对比: %s → %s\n", v1ID, v2ID))
	sb.WriteString(fmt.Sprintf("操作人: %s | 时间: %s\n", v2.OperatorID, v2.Timestamp))
	sb.WriteString(fmt.Sprintf("操作类型: %s\n", v2.ActionType))
	sb.WriteString(strings.Repeat("-", 60) + "\n")

	// Use the Differ to generate field-level diff
	fieldDiff := FieldDiff{
		FieldName:  "版本",
		OldValue:  fmt.Sprintf("v%d", v1.Version),
		NewValue:  fmt.Sprintf("v%d", v2.Version),
		ChangeType: "modified",
	}

	sb.WriteString(fmt.Sprintf("%s → %s\n", v1.Timestamp, v2.Timestamp))
	sb.WriteString(fmt.Sprintf("变更类型: %s\n", fieldDiff.ChangeType))

	return sb.String(), nil
}

// ComparePath shows the complete change path between two nodes
func (v *VersionDiff) ComparePath(from, to *models.VersionNode) (string, error) {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("变更路径: %s/%s v%d → v%d\n",
		from.PatientID, from.OrderID, from.Version, to.Version))
	sb.WriteString(strings.Repeat("=", 60) + "\n")

	// Build path description
	path := v.buildPathDescription(from, to)
	sb.WriteString(path)

	return sb.String(), nil
}

// GraphView generates a graph visualization
func (v *VersionDiff) GraphView(graph *models.VersionGraph, orderID string) (string, error) {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("医嘱 %s 版本图:\n", orderID))
	sb.WriteString(strings.Repeat("-", 40) + "\n")

	// Find all nodes for this order
	var nodes []*models.VersionNode
	for _, node := range graph.Nodes {
		if node.OrderID == orderID {
			nodes = append(nodes, node)
		}
	}

	// Sort by version
	for i := 0; i < len(nodes)-1; i++ {
		for j := i + 1; j < len(nodes); j++ {
			if nodes[i].Version > nodes[j].Version {
				nodes[i], nodes[j] = nodes[j], nodes[i]
			}
		}
	}

	// Render tree
	for _, node := range nodes {
		prefix := "├─ "
		if node.Version == len(nodes) {
			prefix = "└─ "
		}
		color := ""
		if v.differ.colorEnabled {
			color = ColorBlue
		}
		sb.WriteString(fmt.Sprintf("%s%s[%s] v%d @ %s by %s%s\n",
			prefix, color, node.ActionType, node.Version, node.Timestamp, node.OperatorID, ColorReset))
	}

	return sb.String(), nil
}

func (v *VersionDiff) buildPathDescription(from, to *models.VersionNode) string {
	var sb strings.Builder
	current := to
	for current.Version > from.Version {
		sb.WriteString(fmt.Sprintf("  v%d: %s (%s by %s)\n",
			current.Version, current.ActionType, current.Timestamp, current.OperatorID))
		// Find parent - simplified, would need edge traversal
		break // TODO: implement proper parent lookup
	}
	return sb.String()
}