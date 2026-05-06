package engine

import (
	"fmt"

	"his-order-tracer/pkg/models"
)

// Chain represents a patient's order chain
type Chain struct {
	PatientID   string
	AdmissionID string
	Nodes       []*models.VersionNode
	StartTime   string
	EndTime     string
}

// PatientChain generates patient order chains
type PatientChain struct {
	queryEngine *QueryEngine
}

// NewPatientChain creates a new PatientChain generator
func NewPatientChain(queryEngine *QueryEngine) *PatientChain {
	return &PatientChain{queryEngine: queryEngine}
}

// GenerateChain generates an order chain for a patient
func (c *PatientChain) GenerateChain(patientID, admissionID string) (*Chain, error) {
	chain := &Chain{
		PatientID:   patientID,
		AdmissionID: admissionID,
		Nodes:       make([]*models.VersionNode, 0),
	}

	// Query all versions for this patient
	nodes, err := c.queryEngine.QueryByPatientID(patientID, nil)
	if err != nil {
		return nil, err
	}

	// Filter by admission ID if provided (could be encoded in order metadata)
	// For now, include all nodes
	chain.Nodes = nodes

	// Set time boundaries
	if len(nodes) > 0 {
		chain.StartTime = nodes[0].Timestamp
		chain.EndTime = nodes[len(nodes)-1].Timestamp
	}

	return chain, nil
}

// MergeChains merges chains from different departments (for patient transfers)
func (c *PatientChain) MergeChains(chains ...*Chain) *Chain {
	if len(chains) == 0 {
		return nil
	}

	merged := &Chain{
		PatientID: chains[0].PatientID,
		Nodes:     make([]*models.VersionNode, 0),
	}

	for _, chain := range chains {
		merged.Nodes = append(merged.Nodes, chain.Nodes...)
	}

	return merged
}