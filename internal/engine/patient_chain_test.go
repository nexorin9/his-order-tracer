package engine

import (
	"testing"
	"time"

	"his-order-tracer/pkg/models"
)

func TestPatientChain_GenerateChain(t *testing.T) {
	// Create a version graph with test nodes
	graph := models.NewVersionGraph()

	// Add test nodes for a patient
	nodes := []*models.VersionNode{
		{
			OrderID:    "ORD001",
			Version:    1,
			Timestamp:  time.Now().Add(-48 * time.Hour).Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC001",
			PatientID:  "P001",
			DoctorID:   "DOC001",
		},
		{
			OrderID:    "ORD001",
			Version:    2,
			Timestamp:  time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
			ActionType: "MODIFY",
			OperatorID: "DOC002",
			PatientID:  "P001",
			DoctorID:   "DOC001",
		},
		{
			OrderID:    "ORD002",
			Version:    1,
			Timestamp:  time.Now().Add(-12 * time.Hour).Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC001",
			PatientID:  "P001",
			DoctorID:   "DOC001",
		},
	}

	for _, node := range nodes {
		graph.AddNode(node)
	}

	queryEngine := NewQueryEngine(graph)
	patientChain := NewPatientChain(queryEngine)

	t.Run("GenerateChain基本功能", func(t *testing.T) {
		chain, err := patientChain.GenerateChain("P001", "")
		if err != nil {
			t.Fatalf("GenerateChain failed: %v", err)
		}

		if chain.PatientID != "P001" {
			t.Errorf("Expected PatientID P001, got %s", chain.PatientID)
		}

		if len(chain.Nodes) != 3 {
			t.Errorf("Expected 3 nodes, got %d", len(chain.Nodes))
		}

		// Check time boundaries
		if chain.StartTime == "" {
			t.Error("Expected StartTime to be set")
		}
		if chain.EndTime == "" {
			t.Error("Expected EndTime to be set")
		}
	})

	t.Run("GenerateChain不存在患者", func(t *testing.T) {
		_, err := patientChain.GenerateChain("NONEXISTENT", "")
		if err != nil {
			t.Fatalf("GenerateChain failed for nonexistent patient: %v", err)
		}
	})

	t.Run("GenerateChain空患者ID", func(t *testing.T) {
		chain, err := patientChain.GenerateChain("", "")
		if err != nil {
			t.Fatalf("GenerateChain failed for empty patient ID: %v", err)
		}
		if len(chain.Nodes) != 0 {
			t.Errorf("Expected 0 nodes for empty patient ID, got %d", len(chain.Nodes))
		}
	})
}

func TestPatientChain_MergeChains(t *testing.T) {
	graph := models.NewVersionGraph()

	// Create nodes for two departments
	dept1Nodes := []*models.VersionNode{
		{
			OrderID:    "ORD001",
			Version:    1,
			Timestamp:  time.Now().Add(-48 * time.Hour).Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC001",
			PatientID:  "P001",
			DoctorID:   "DOC001",
		},
	}

	dept2Nodes := []*models.VersionNode{
		{
			OrderID:    "ORD002",
			Version:    1,
			Timestamp:  time.Now().Add(-24 * time.Hour).Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC002",
			PatientID:  "P001",
			DoctorID:   "DOC002",
		},
	}

	for _, node := range append(dept1Nodes, dept2Nodes...) {
		graph.AddNode(node)
	}

	queryEngine := NewQueryEngine(graph)
	patientChain := NewPatientChain(queryEngine)

	chain1, _ := patientChain.GenerateChain("P001", "ADM001")
	chain2, _ := patientChain.GenerateChain("P001", "ADM002")

	t.Run("MergeChains基本功能", func(t *testing.T) {
		merged := patientChain.MergeChains(chain1, chain2)
		if merged == nil {
			t.Fatal("MergeChains returned nil")
		}

		if merged.PatientID != "P001" {
			t.Errorf("Expected PatientID P001, got %s", merged.PatientID)
		}

		if len(merged.Nodes) != 2 {
			t.Errorf("Expected 2 merged nodes, got %d", len(merged.Nodes))
		}
	})

	t.Run("MergeChains单个链", func(t *testing.T) {
		merged := patientChain.MergeChains(chain1)
		if merged == nil {
			t.Fatal("MergeChains returned nil for single chain")
		}
		if len(merged.Nodes) != 1 {
			t.Errorf("Expected 1 node, got %d", len(merged.Nodes))
		}
	})

	t.Run("MergeChains空链", func(t *testing.T) {
		merged := patientChain.MergeChains()
		if merged != nil {
			t.Error("Expected nil for empty chains")
		}
	})

	t.Run("MergeChains多链合并", func(t *testing.T) {
		emptyChain := &Chain{PatientID: "P001", Nodes: make([]*models.VersionNode, 0)}
		merged := patientChain.MergeChains(chain1, emptyChain, chain2)
		if len(merged.Nodes) != 2 {
			t.Errorf("Expected 2 nodes after merging with empty, got %d", len(merged.Nodes))
		}
	})
}

func TestPatientChain_时间重叠处理(t *testing.T) {
	graph := models.NewVersionGraph()

	baseTime := time.Now().Add(-24 * time.Hour)

	// Create multiple orders at the same time (overlapping)
	overlappingNodes := []*models.VersionNode{
		{
			OrderID:    "ORD001",
			Version:    1,
			Timestamp:  baseTime.Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC001",
			PatientID:  "P001",
			DoctorID:   "DOC001",
		},
		{
			OrderID:    "ORD002",
			Version:    1,
			Timestamp:  baseTime.Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC001",
			PatientID:  "P001",
			DoctorID:   "DOC001",
		},
		{
			OrderID:    "ORD003",
			Version:    1,
			Timestamp:  baseTime.Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC002",
			PatientID:  "P001",
			DoctorID:   "DOC002",
		},
	}

	for _, node := range overlappingNodes {
		graph.AddNode(node)
	}

	queryEngine := NewQueryEngine(graph)
	patientChain := NewPatientChain(queryEngine)

	t.Run("处理时间重叠的多条医嘱", func(t *testing.T) {
		chain, err := patientChain.GenerateChain("P001", "")
		if err != nil {
			t.Fatalf("GenerateChain failed: %v", err)
		}

		if len(chain.Nodes) != 3 {
			t.Errorf("Expected 3 nodes for overlapping time, got %d", len(chain.Nodes))
		}
	})
}

func TestPatientChain_跨科室流转(t *testing.T) {
	graph := models.NewVersionGraph()

	// Simulate patient transfer between departments
	dept1Time := time.Now().Add(-72 * time.Hour)
	dept2Time := time.Now().Add(-48 * time.Hour)
	dept3Time := time.Now().Add(-24 * time.Hour)

	transferNodes := []*models.VersionNode{
		// Department 1
		{
			OrderID:    "ORD001",
			Version:    1,
			Timestamp:  dept1Time.Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC001",
			PatientID:  "P001",
			DoctorID:   "DOC001",
		},
		// Transition to Department 2
		{
			OrderID:    "ORD001",
			Version:    2,
			Timestamp:  dept2Time.Format(time.RFC3339),
			ActionType: "MODIFY",
			OperatorID: "DOC002",
			PatientID:  "P001",
			DoctorID:   "DOC002",
		},
		// Department 2 new order
		{
			OrderID:    "ORD002",
			Version:    1,
			Timestamp:  dept2Time.Add(1 * time.Hour).Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC002",
			PatientID:  "P001",
			DoctorID:   "DOC002",
		},
		// Department 3
		{
			OrderID:    "ORD003",
			Version:    1,
			Timestamp:  dept3Time.Format(time.RFC3339),
			ActionType: "NEW",
			OperatorID: "DOC003",
			PatientID:  "P001",
			DoctorID:   "DOC003",
		},
	}

	for _, node := range transferNodes {
		graph.AddNode(node)
	}

	queryEngine := NewQueryEngine(graph)
	patientChain := NewPatientChain(queryEngine)

	t.Run("跨科室流转链生成", func(t *testing.T) {
		chain, err := patientChain.GenerateChain("P001", "")
		if err != nil {
			t.Fatalf("GenerateChain failed: %v", err)
		}

		if len(chain.Nodes) != 4 {
			t.Errorf("Expected 4 nodes for cross-department transfer, got %d", len(chain.Nodes))
		}

		// Verify nodes are ordered by timestamp
		for i := 1; i < len(chain.Nodes); i++ {
			prevTime, _ := time.Parse(time.RFC3339, chain.Nodes[i-1].Timestamp)
			currTime, _ := time.Parse(time.RFC3339, chain.Nodes[i].Timestamp)
			if currTime.Before(prevTime) {
				t.Error("Nodes are not ordered by timestamp")
			}
		}
	})
}
