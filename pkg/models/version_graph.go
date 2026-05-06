package models

import (
	"fmt"
	"sync"
)

// VersionGraph represents the order version graph
type VersionGraph struct {
	Nodes []*VersionNode
	Edges []*Edge
	mu    sync.RWMutex
	nodeMap map[string]*VersionNode
}

// NewVersionGraph creates a new VersionGraph
func NewVersionGraph() *VersionGraph {
	return &VersionGraph{
		Nodes:   make([]*VersionNode, 0),
		Edges:   make([]*Edge, 0),
		nodeMap: make(map[string]*VersionNode),
	}
}

// AddNode adds a node to the graph
func (g *VersionGraph) AddNode(node *VersionNode) {
	g.mu.Lock()
	defer g.mu.Unlock()

	nodeID := node.GetID()
	if _, exists := g.nodeMap[nodeID]; !exists {
		g.Nodes = append(g.Nodes, node)
		g.nodeMap[nodeID] = node
	}
}

// AddEdge adds an edge to the graph
func (g *VersionGraph) AddEdge(fromID, toID string, changeType EdgeType) {
	g.mu.Lock()
	defer g.mu.Unlock()

	edge := &Edge{
		FromVersion: fromID,
		ToVersion:  toID,
		ChangeType: changeType,
	}
	g.Edges = append(g.Edges, edge)
}

// FindNode finds a node by order ID and version
func (g *VersionGraph) FindNode(orderID string, version int) *VersionNode {
	g.mu.RLock()
	defer g.mu.RUnlock()

	nodeID := fmt.Sprintf("%s-v%d", orderID, version)
	return g.nodeMap[nodeID]
}

// GetNodeCount returns the number of nodes in the graph
func (g *VersionGraph) GetNodeCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.Nodes)
}

// GetEdgeCount returns the number of edges in the graph
func (g *VersionGraph) GetEdgeCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.Edges)
}