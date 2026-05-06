package diff

import (
	"strings"
	"testing"
	"time"

	"his-order-tracer/pkg/models"
)

func TestVersionDiff_CompareTwoVersions(t *testing.T) {
	vd := NewVersionDiff(false)
	v1 := &models.VersionNode{
		OrderID:    "ORD-001",
		Version:    1,
		Timestamp:  "2024-01-01 10:00:00",
		ActionType: "NEW",
		OperatorID: "DOC-001",
	}
	v2 := &models.VersionNode{
		OrderID:    "ORD-001",
		Version:    2,
		Timestamp:  "2024-01-01 11:00:00",
		ActionType: "MODIFY",
		OperatorID: "DOC-002",
	}
	output, err := vd.CompareTwoVersions(v1, v2)
	if err != nil {
		t.Fatalf("CompareTwoVersions failed: %v", err)
	}
	if !strings.Contains(output, "版本对比") {
		t.Fatal("Output should contain version comparison header")
	}
	if !strings.Contains(output, "ORD-001-v1") || !strings.Contains(output, "ORD-001-v2") {
		t.Fatal("Output should contain order IDs with versions")
	}
}

func TestVersionDiff_ComparePath(t *testing.T) {
	vd := NewVersionDiff(false)
	from := &models.VersionNode{
		OrderID:    "ORD-001",
		Version:    1,
		PatientID:  "PAT-001",
		Timestamp:  "2024-01-01 10:00:00",
		ActionType: "NEW",
		OperatorID: "DOC-001",
	}
	to := &models.VersionNode{
		OrderID:    "ORD-001",
		Version:    3,
		PatientID:  "PAT-001",
		Timestamp:  "2024-01-01 12:00:00",
		ActionType: "MODIFY",
		OperatorID: "DOC-002",
	}
	output, err := vd.ComparePath(from, to)
	if err != nil {
		t.Fatalf("ComparePath failed: %v", err)
	}
	if !strings.Contains(output, "变更路径") {
		t.Fatal("Output should contain path header")
	}
	if !strings.Contains(output, "ORD-001") {
		t.Fatal("Output should contain order ID")
	}
}

func TestVersionDiff_GraphView(t *testing.T) {
	vd := NewVersionDiff(false)
	graph := &models.VersionGraph{
		Nodes: []*models.VersionNode{
			{
				OrderID:    "ORD-001",
				Version:    1,
				Timestamp:  "2024-01-01 10:00:00",
				ActionType: "NEW",
				OperatorID: "DOC-001",
			},
			{
				OrderID:    "ORD-001",
				Version:    2,
				Timestamp:  "2024-01-01 11:00:00",
				ActionType: "MODIFY",
				OperatorID: "DOC-002",
			},
		},
		Edges:   []*models.Edge{},
		nodeMap:  make(map[string]*models.VersionNode),
	}
	for _, n := range graph.Nodes {
		key := n.OrderID + "-v" + string(rune(n.Version+'0'))
		graph.nodeMap[key] = n
	}
	output, err := vd.GraphView(graph, "ORD-001")
	if err != nil {
		t.Fatalf("GraphView failed: %v", err)
	}
	if !strings.Contains(output, "ORD-001") {
		t.Fatal("Output should contain order ID")
	}
	if !strings.Contains(output, "NEW") {
		t.Fatal("Output should contain action type")
	}
}

func TestVersionDiff_GraphView_EmptyGraph(t *testing.T) {
	vd := NewVersionDiff(false)
	graph := &models.VersionGraph{
		Nodes:   []*models.VersionNode{},
		Edges:   []*models.Edge{},
		nodeMap: make(map[string]*models.VersionNode),
	}
	output, err := vd.GraphView(graph, "ORD-001")
	if err != nil {
		t.Fatalf("GraphView failed: %v", err)
	}
	// Should output empty graph view without error
	if !strings.Contains(output, "版本图") {
		t.Fatal("Output should contain graph header")
	}
}

func TestVersionDiff_GraphView_MultipleOrders(t *testing.T) {
	vd := NewVersionDiff(false)
	graph := &models.VersionGraph{
		Nodes: []*models.VersionNode{
			{
				OrderID:    "ORD-001",
				Version:    1,
				Timestamp:  "2024-01-01 10:00:00",
				ActionType: "NEW",
				OperatorID: "DOC-001",
			},
			{
				OrderID:    "ORD-002",
				Version:    1,
				Timestamp:  "2024-01-01 10:00:00",
				ActionType: "NEW",
				OperatorID: "DOC-001",
			},
		},
		Edges:   []*models.Edge{},
		nodeMap: make(map[string]*models.VersionNode),
	}
	output, err := vd.GraphView(graph, "ORD-001")
	if err != nil {
		t.Fatalf("GraphView failed: %v", err)
	}
	// Should only show ORD-001 nodes
	if !strings.Contains(output, "ORD-001") {
		t.Fatal("Output should contain order ID")
	}
	if strings.Contains(output, "ORD-002") {
		t.Fatal("Output should not contain ORD-002")
	}
}

func TestVersionDiff_ColorSupport(t *testing.T) {
	vd := NewVersionDiff(true)
	v1 := &models.VersionNode{
		OrderID:    "ORD-001",
		Version:    1,
		Timestamp:  "2024-01-01 10:00:00",
		ActionType: "NEW",
		OperatorID: "DOC-001",
	}
	v2 := &models.VersionNode{
		OrderID:    "ORD-001",
		Version:    2,
		Timestamp:  "2024-01-01 11:00:00",
		ActionType: "MODIFY",
		OperatorID: "DOC-002",
	}
	output, err := vd.CompareTwoVersions(v1, v2)
	if err != nil {
		t.Fatalf("CompareTwoVersions failed: %v", err)
	}
	// With color enabled, should contain ANSI codes
	if !strings.Contains(output, "\033[") {
		t.Fatal("Output should contain ANSI color codes when color is enabled")
	}
}

func TestVersionDiff_CompareVersionsWithTime(t *testing.T) {
	vd := NewVersionDiff(false)
	v1 := &models.VersionNode{
		OrderID:    "ORD-001",
		Version:    1,
		Timestamp:  time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC).Format("2006-01-02 15:04:05"),
		ActionType: "NEW",
		OperatorID: "DOC-001",
	}
	v2 := &models.VersionNode{
		OrderID:    "ORD-001",
		Version:    2,
		Timestamp:  time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC).Format("2006-01-02 15:04:05"),
		ActionType: "STOP",
		OperatorID: "DOC-002",
	}
	output, err := vd.CompareTwoVersions(v1, v2)
	if err != nil {
		t.Fatalf("CompareTwoVersions failed: %v", err)
	}
	if !strings.Contains(output, "STOP") {
		t.Fatal("Output should contain action type STOP")
	}
}