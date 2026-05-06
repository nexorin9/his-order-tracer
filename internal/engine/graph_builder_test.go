package engine

import (
	"fmt"
	"testing"

	"his-order-tracer/pkg/models"
)

func TestGraphBuilder_BuildGraph(t *testing.T) {
	builder := NewGraphBuilder()

	// Create 100 mock operation logs
	operations := make([]*models.OperationLog, 100)
	for i := 0; i < 100; i++ {
		operations[i] = &models.OperationLog{
			ID:            intToStr(i + 1),
			PatientID:     "P001",
			DoctorID:      "D001",
			OrderID:       "ORD001",
			ActionType:    "MODIFY",
			BeforeContent: "dose: 10mg",
			AfterContent:  "dose: 20mg",
			Timestamp:     "2024-01-01T10:00:00Z",
			OperatorID:    "OP001",
			StationIP:     "192.168.1.1",
		}
	}

	graph, err := builder.BuildGraph(operations)
	if err != nil {
		t.Fatalf("BuildGraph failed: %v", err)
	}

	// Verify node count
	if graph.GetNodeCount() != 100 {
		t.Errorf("Expected 100 nodes, got %d", graph.GetNodeCount())
	}

	// Verify edge count (99 edges: 100 nodes with versions 1-100, edges from v1->v2, v2->v3, ...)
	if graph.GetEdgeCount() != 99 {
		t.Errorf("Expected 99 edges, got %d", graph.GetEdgeCount())
	}

	// Verify node structure
	firstNode := graph.FindNode("ORD001", 1)
	if firstNode == nil {
		t.Fatal("Expected to find node ORD001-v1")
	}
	if firstNode.OrderID != "ORD001" {
		t.Errorf("Expected OrderID ORD001, got %s", firstNode.OrderID)
	}
	if firstNode.Version != 1 {
		t.Errorf("Expected version 1, got %d", firstNode.Version)
	}

	lastNode := graph.FindNode("ORD001", 100)
	if lastNode == nil {
		t.Fatal("Expected to find node ORD001-v100")
	}
	if lastNode.Version != 100 {
		t.Errorf("Expected version 100, got %d", lastNode.Version)
	}

	// Verify version continuity
	for v := 2; v <= 100; v++ {
		node := graph.FindNode("ORD001", v)
		if node == nil {
			t.Errorf("Expected to find node ORD001-v%d", v)
		}
	}
}

func TestGraphBuilder_AddOperation(t *testing.T) {
	builder := NewGraphBuilder()

	// Add 10 operations one by one
	for i := 0; i < 10; i++ {
		op := &models.OperationLog{
			ID:            intToStr(i + 1),
			PatientID:     "P001",
			DoctorID:      "D001",
			OrderID:       "ORD002",
			ActionType:    "NEW",
			BeforeContent: "",
			AfterContent:  "new order content",
			Timestamp:     "2024-01-01T10:00:00Z",
			OperatorID:    "OP001",
			StationIP:     "192.168.1.1",
		}

		node, err := builder.AddOperation(op)
		if err != nil {
			t.Fatalf("AddOperation failed: %v", err)
		}

		if node.Version != i+1 {
			t.Errorf("Expected version %d, got %d", i+1, node.Version)
		}
	}

	graph := builder.graph
	if graph.GetNodeCount() != 10 {
		t.Errorf("Expected 10 nodes, got %d", graph.GetNodeCount())
	}

	if graph.GetEdgeCount() != 9 {
		t.Errorf("Expected 9 edges, got %d", graph.GetEdgeCount())
	}
}

func TestGraphBuilder_MultiOrder(t *testing.T) {
	builder := NewGraphBuilder()

	// Add operations for 3 different orders
	orderIDs := []string{"ORD001", "ORD002", "ORD003"}
	for _, orderID := range orderIDs {
		for i := 0; i < 5; i++ {
			op := &models.OperationLog{
				ID:            orderID + "_" + intToStr(i+1),
				PatientID:     "P001",
				DoctorID:      "D001",
				OrderID:       orderID,
				ActionType:    "MODIFY",
				BeforeContent: "before",
				AfterContent:  "after",
				Timestamp:     "2024-01-01T10:00:00Z",
				OperatorID:    "OP001",
				StationIP:     "192.168.1.1",
			}
			_, err := builder.AddOperation(op)
			if err != nil {
				t.Fatalf("AddOperation failed: %v", err)
			}
		}
	}

	graph := builder.graph
	if graph.GetNodeCount() != 15 {
		t.Errorf("Expected 15 nodes, got %d", graph.GetNodeCount())
	}

	// 5 versions per order = 4 edges per order = 12 edges total
	if graph.GetEdgeCount() != 12 {
		t.Errorf("Expected 12 edges, got %d", graph.GetEdgeCount())
	}

	// Verify each order has 5 versions
	for _, orderID := range orderIDs {
		for v := 1; v <= 5; v++ {
			node := graph.FindNode(orderID, v)
			if node == nil {
				t.Errorf("Expected to find node %s-v%d", orderID, v)
			}
		}
	}
}

func TestGraphBuilder_ForkScenario(t *testing.T) {
	builder := NewGraphBuilder()

	// Simulate a fork scenario: same order modified by different operators at similar times
	// Version 1
	op1 := &models.OperationLog{
		ID:            "1",
		PatientID:     "P001",
		DoctorID:      "D001",
		OrderID:       "ORD_FORK",
		ActionType:    "NEW",
		BeforeContent: "",
		AfterContent:  "original content",
		Timestamp:     "2024-01-01T10:00:00Z",
		OperatorID:    "OP001",
		StationIP:     "192.168.1.1",
	}
	builder.AddOperation(op1)

	// Version 2 - first modification
	op2 := &models.OperationLog{
		ID:            "2",
		PatientID:     "P001",
		DoctorID:      "D002",
		OrderID:       "ORD_FORK",
		ActionType:    "MODIFY",
		BeforeContent: "original content",
		AfterContent:  "modified by D002",
		Timestamp:     "2024-01-01T10:01:00Z",
		OperatorID:    "OP002",
		StationIP:     "192.168.1.2",
	}
	builder.AddOperation(op2)

	// Version 3 - second modification (simulating fork - concurrent edit)
	op3 := &models.OperationLog{
		ID:            "3",
		PatientID:     "P001",
		DoctorID:      "D003",
		OrderID:       "ORD_FORK",
		ActionType:    "MODIFY",
		BeforeContent: "original content",
		AfterContent:  "modified by D003",
		Timestamp:     "2024-01-01T10:01:30Z",
		OperatorID:    "OP003",
		StationIP:     "192.168.1.3",
	}
	builder.AddOperation(op3)

	graph := builder.graph
	// 3 nodes, 2 edges (v1->v2, v2->v3)
	if graph.GetNodeCount() != 3 {
		t.Errorf("Expected 3 nodes, got %d", graph.GetNodeCount())
	}

	if graph.GetEdgeCount() != 2 {
		t.Errorf("Expected 2 edges, got %d", graph.GetEdgeCount())
	}
}

func TestGraphBuilder_EmptyInput(t *testing.T) {
	builder := NewGraphBuilder()

	_, err := builder.BuildGraph([]*models.OperationLog{})
	if err == nil {
		t.Error("Expected error for empty input, got nil")
	}
}

func intToStr(n int) string {
	return fmt.Sprintf("%d", n)
}