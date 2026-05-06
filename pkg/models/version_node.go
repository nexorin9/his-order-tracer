package models

import (
	"fmt"
)

// VersionNode represents a version of an order
type VersionNode struct {
	ID         string `json:"id"`
	OrderID    string `json:"order_id"`
	Version    int    `json:"version"`
	Timestamp  string `json:"timestamp"`
	ActionType string `json:"action_type"`
	OperatorID string `json:"operator_id"`
	PatientID  string `json:"patient_id"`
	DoctorID   string `json:"doctor_id"`
}

// GetID returns the unique ID for this node
func (n *VersionNode) GetID() string {
	return fmt.Sprintf("%s-v%d", n.OrderID, n.Version)
}