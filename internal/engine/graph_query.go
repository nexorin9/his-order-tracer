package engine

import (
	"fmt"
	"time"

	"his-order-tracer/pkg/models"
)

// TimeRange represents a time range for queries
type TimeRange struct {
	Start time.Time
	End   time.Time
}

// QueryEngine queries the version graph
type QueryEngine struct {
	graph *models.VersionGraph
}

// NewQueryEngine creates a new QueryEngine
func NewQueryEngine(graph *models.VersionGraph) *QueryEngine {
	return &QueryEngine{graph: graph}
}

// QueryByOrderID queries all versions of an order
func (e *QueryEngine) QueryByOrderID(orderID string) ([]*models.VersionNode, error) {
	var results []*models.VersionNode
	for _, node := range e.graph.Nodes {
		if node.OrderID == orderID {
			results = append(results, node)
		}
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("未找到医嘱: %s", orderID)
	}
	return results, nil
}

// QueryByPatientID queries all orders for a patient within time range
func (e *QueryEngine) QueryByPatientID(patientID string, timeRange *TimeRange) ([]*models.VersionNode, error) {
	var results []*models.VersionNode
	for _, node := range e.graph.Nodes {
		if node.PatientID == patientID {
			if timeRange == nil || e.isInTimeRange(node.Timestamp, timeRange) {
				results = append(results, node)
			}
		}
	}
	return results, nil
}

// QueryByDoctorID queries all orders operated by a doctor
func (e *QueryEngine) QueryByDoctorID(doctorID string, timeRange *TimeRange) ([]*models.VersionNode, error) {
	var results []*models.VersionNode
	for _, node := range e.graph.Nodes {
		if node.DoctorID == doctorID {
			if timeRange == nil || e.isInTimeRange(node.Timestamp, timeRange) {
				results = append(results, node)
			}
		}
	}
	return results, nil
}

// QueryByTimeRange queries all orders within a time range
func (e *QueryEngine) QueryByTimeRange(start, end time.Time) ([]*models.VersionNode, error) {
	timeRange := &TimeRange{Start: start, End: end}
	var results []*models.VersionNode
	for _, node := range e.graph.Nodes {
		if e.isInTimeRange(node.Timestamp, timeRange) {
			results = append(results, node)
		}
	}
	return results, nil
}

func (e *QueryEngine) isInTimeRange(timestamp string, timeRange *TimeRange) bool {
	nodeTime, err := time.Parse(time.RFC3339, timestamp)
	if err != nil {
		return false
	}
	return nodeTime.After(timeRange.Start) && nodeTime.Before(timeRange.End)
}