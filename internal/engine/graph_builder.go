// Package engine provides the version graph building and query engine
package engine

import (
	"fmt"

	"his-order-tracer/pkg/models"
)

// GraphBuilder builds a version graph from operation logs
type GraphBuilder struct {
	graph *models.VersionGraph
}

// NewGraphBuilder creates a new GraphBuilder
func NewGraphBuilder() *GraphBuilder {
	return &GraphBuilder{
		graph: models.NewVersionGraph(),
	}
}

// BuildGraph builds a version graph from operation logs
func (b *GraphBuilder) BuildGraph(operations []*models.OperationLog) (*models.VersionGraph, error) {
	if len(operations) == 0 {
		return nil, fmt.Errorf("没有操作日志")
	}

	for _, op := range operations {
		node := &models.VersionNode{
			OrderID:    op.OrderID,
			Version:    b.getNextVersion(op.OrderID),
			Timestamp:  op.Timestamp,
			ActionType: op.ActionType,
			OperatorID: op.OperatorID,
			PatientID:  op.PatientID,
			DoctorID:   op.DoctorID,
		}
		b.graph.AddNode(node)

		// Add edge to parent version if exists
		if node.Version > 1 {
			parentNode := b.graph.FindNode(op.OrderID, node.Version-1)
			if parentNode != nil {
				b.graph.AddEdge(parentNode.ID, node.ID, models.EdgeChange)
			}
		}
	}

	return b.graph, nil
}

func (b *GraphBuilder) getNextVersion(orderID string) int {
	maxVersion := 0
	for _, node := range b.graph.Nodes {
		if node.OrderID == orderID && node.Version > maxVersion {
			maxVersion = node.Version
		}
	}
	return maxVersion + 1
}

// AddOperation adds a single operation to the graph incrementally
func (b *GraphBuilder) AddOperation(op *models.OperationLog) (*models.VersionNode, error) {
	version := b.getNextVersion(op.OrderID)
	node := &models.VersionNode{
		OrderID:    op.OrderID,
		Version:    version,
		Timestamp:  op.Timestamp,
		ActionType: op.ActionType,
		OperatorID: op.OperatorID,
		PatientID:  op.PatientID,
		DoctorID:   op.DoctorID,
	}
	b.graph.AddNode(node)

	if version > 1 {
		parentNode := b.graph.FindNode(op.OrderID, version-1)
		if parentNode != nil {
			b.graph.AddEdge(parentNode.ID, node.ID, models.EdgeChange)
		}
	}

	return node, nil
}