package engine

import (
	"testing"
	"time"

	"his-order-tracer/pkg/models"
)

func TestQueryEngine_QueryByOrderID(t *testing.T) {
	graph := createTestGraph()

	engine := NewQueryEngine(graph)

	tests := []struct {
		name    string
		orderID string
		wantLen int
		wantErr bool
	}{
		{
			name:    "查询存在的医嘱",
			orderID: "ORDER-001",
			wantLen: 3,
			wantErr: false,
		},
		{
			name:    "查询另一个存在的医嘱",
			orderID: "ORDER-002",
			wantLen: 2,
			wantErr: false,
		},
		{
			name:    "查询不存在的医嘱",
			orderID: "ORDER-999",
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := engine.QueryByOrderID(tt.orderID)
			if (err != nil) != tt.wantErr {
				t.Errorf("QueryByOrderID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(nodes) != tt.wantLen {
				t.Errorf("QueryByOrderID() got %d nodes, want %d", len(nodes), tt.wantLen)
			}
		})
	}
}

func TestQueryEngine_QueryByPatientID(t *testing.T) {
	graph := createTestGraph()
	engine := NewQueryEngine(graph)

	tests := []struct {
		name      string
		patientID string
		timeRange *TimeRange
		wantLen   int
		wantErr   bool
	}{
		{
			name:      "查询患者所有医嘱",
			patientID: "PATIENT-001",
			timeRange: nil,
			wantLen:   5,
			wantErr:   false,
		},
		{
			name:      "查询另一个患者的医嘱",
			patientID: "PATIENT-002",
			timeRange: nil,
			wantLen:   2,
			wantErr:   false,
		},
		{
			name:      "查询不存在的患者",
			patientID: "PATIENT-999",
			timeRange: nil,
			wantLen:   0,
			wantErr:   false,
		},
		{
			name:      "查询患者并限制时间范围",
			patientID: "PATIENT-001",
			timeRange: &TimeRange{
				Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 1, 3, 23, 59, 59, 0, time.UTC),
			},
			wantLen: 3,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := engine.QueryByPatientID(tt.patientID, tt.timeRange)
			if (err != nil) != tt.wantErr {
				t.Errorf("QueryByPatientID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(nodes) != tt.wantLen {
				t.Errorf("QueryByPatientID() got %d nodes, want %d", len(nodes), tt.wantLen)
			}
		})
	}
}

func TestQueryEngine_QueryByDoctorID(t *testing.T) {
	graph := createTestGraph()
	engine := NewQueryEngine(graph)

	tests := []struct {
		name      string
		doctorID  string
		timeRange *TimeRange
		wantLen   int
		wantErr   bool
	}{
		{
			name:      "查询医生的所有操作",
			doctorID:  "DOCTOR-001",
			timeRange: nil,
			wantLen:   5,
			wantErr:   false,
		},
		{
			name:      "查询另一个医生的操作",
			doctorID:  "DOCTOR-002",
			timeRange: nil,
			wantLen:   2,
			wantErr:   false,
		},
		{
			name:      "查询不存在的医生",
			doctorID:  "DOCTOR-999",
			timeRange: nil,
			wantLen:   0,
			wantErr:   false,
		},
		{
			name:      "查询医生并限制时间范围",
			doctorID:  "DOCTOR-001",
			timeRange: &TimeRange{
				Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				End:   time.Date(2024, 1, 2, 12, 0, 0, 0, time.UTC),
			},
			wantLen: 2,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := engine.QueryByDoctorID(tt.doctorID, tt.timeRange)
			if (err != nil) != tt.wantErr {
				t.Errorf("QueryByDoctorID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(nodes) != tt.wantLen {
				t.Errorf("QueryByDoctorID() got %d nodes, want %d", len(nodes), tt.wantLen)
			}
		})
	}
}

func TestQueryEngine_QueryByTimeRange(t *testing.T) {
	graph := createTestGraph()
	engine := NewQueryEngine(graph)

	tests := []struct {
		name    string
		start   time.Time
		end     time.Time
		wantLen int
		wantErr bool
	}{
		{
			name:    "查询整年时间范围",
			start:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			end:     time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
			wantLen: 7,
			wantErr: false,
		},
		{
			name:    "查询单日范围",
			start:   time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			end:     time.Date(2024, 1, 2, 23, 59, 59, 0, time.UTC),
			wantLen: 2,
			wantErr: false,
		},
		{
			name:    "查询空范围",
			start:   time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			end:     time.Date(2023, 1, 31, 23, 59, 59, 0, time.UTC),
			wantLen: 0,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes, err := engine.QueryByTimeRange(tt.start, tt.end)
			if (err != nil) != tt.wantErr {
				t.Errorf("QueryByTimeRange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(nodes) != tt.wantLen {
				t.Errorf("QueryByTimeRange() got %d nodes, want %d", len(nodes), tt.wantLen)
			}
		})
	}
}

func TestQueryEngine_isInTimeRange(t *testing.T) {
	graph := createTestGraph()
	engine := NewQueryEngine(graph)

	timeRange := &TimeRange{
		Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2024, 1, 3, 23, 59, 59, 0, time.UTC),
	}

	tests := []struct {
		name      string
		timestamp string
		want      bool
	}{
		{
			name:      "时间在范围内",
			timestamp: "2024-01-02T10:00:00Z",
			want:      true,
		},
		{
			name:      "时间在范围边界",
			timestamp: "2024-01-01T00:00:00Z",
			want:      false,
		},
		{
			name:      "时间在范围边界结尾",
			timestamp: "2024-01-03T23:59:59Z",
			want:      false,
		},
		{
			name:      "时间在范围外",
			timestamp: "2024-01-04T10:00:00Z",
			want:      false,
		},
		{
			name:      "无效时间格式",
			timestamp: "invalid-time",
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := engine.isInTimeRange(tt.timestamp, timeRange)
			if got != tt.want {
				t.Errorf("isInTimeRange() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTimeRange_Helpers(t *testing.T) {
	// Test that TimeRange struct works correctly
	tr := &TimeRange{
		Start: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2024, 12, 31, 23, 59, 59, 0, time.UTC),
	}

	if !tr.Start.Before(tr.End) {
		t.Error("TimeRange Start should be before End")
	}

	// Test IsValid
	if !tr.IsValid() {
		t.Error("TimeRange should be valid")
	}

	// Test with invalid range
	invalidTR := &TimeRange{
		Start: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		End:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	if invalidTR.IsValid() {
		t.Error("TimeRange with Start after End should be invalid")
	}
}

// IsValid checks if the time range is valid
func (tr *TimeRange) IsValid() bool {
	return tr.Start.Before(tr.End)
}

// createTestGraph creates a test graph with known data
func createTestGraph() *models.VersionGraph {
	graph := models.NewVersionGraph()

	// Add nodes for ORDER-001 (3 versions)
	graph.AddNode(&models.VersionNode{
		ID:         "ORDER-001-v1",
		OrderID:    "ORDER-001",
		Version:    1,
		Timestamp:  "2024-01-01T08:00:00Z",
		ActionType: "NEW",
		OperatorID: "DOCTOR-001",
		PatientID:  "PATIENT-001",
		DoctorID:   "DOCTOR-001",
	})
	graph.AddNode(&models.VersionNode{
		ID:         "ORDER-001-v2",
		OrderID:    "ORDER-001",
		Version:    2,
		Timestamp:  "2024-01-02T10:00:00Z",
		ActionType: "MODIFY",
		OperatorID: "DOCTOR-001",
		PatientID:  "PATIENT-001",
		DoctorID:   "DOCTOR-001",
	})
	graph.AddNode(&models.VersionNode{
		ID:         "ORDER-001-v3",
		OrderID:    "ORDER-001",
		Version:    3,
		Timestamp:  "2024-01-03T14:00:00Z",
		ActionType: "STOP",
		OperatorID: "DOCTOR-002",
		PatientID:  "PATIENT-001",
		DoctorID:   "DOCTOR-001",
	})

	// Add nodes for ORDER-002 (2 versions)
	graph.AddNode(&models.VersionNode{
		ID:         "ORDER-002-v1",
		OrderID:    "ORDER-002",
		Version:    1,
		Timestamp:  "2024-01-02T09:00:00Z",
		ActionType: "NEW",
		OperatorID: "DOCTOR-001",
		PatientID:  "PATIENT-001",
		DoctorID:   "DOCTOR-001",
	})
	graph.AddNode(&models.VersionNode{
		ID:         "ORDER-002-v2",
		OrderID:    "ORDER-002",
		Version:    2,
		Timestamp:  "2024-01-04T11:00:00Z",
		ActionType: "MODIFY",
		OperatorID: "DOCTOR-001",
		PatientID:  "PATIENT-001",
		DoctorID:   "DOCTOR-001",
	})

	// Add nodes for ORDER-003 (2 versions) - different patient
	graph.AddNode(&models.VersionNode{
		ID:         "ORDER-003-v1",
		OrderID:    "ORDER-003",
		Version:    1,
		Timestamp:  "2024-01-05T08:00:00Z",
		ActionType: "NEW",
		OperatorID: "DOCTOR-002",
		PatientID:  "PATIENT-002",
		DoctorID:   "DOCTOR-002",
	})
	graph.AddNode(&models.VersionNode{
		ID:         "ORDER-003-v2",
		OrderID:    "ORDER-003",
		Version:    2,
		Timestamp:  "2024-01-06T10:00:00Z",
		ActionType: "CANCEL",
		OperatorID: "DOCTOR-002",
		PatientID:  "PATIENT-002",
		DoctorID:   "DOCTOR-002",
	})

	// Add edges
	graph.AddEdge("ORDER-001-v1", "ORDER-001-v2", models.EdgeChange)
	graph.AddEdge("ORDER-001-v2", "ORDER-001-v3", models.EdgeChange)
	graph.AddEdge("ORDER-002-v1", "ORDER-002-v2", models.EdgeChange)
	graph.AddEdge("ORDER-003-v1", "ORDER-003-v2", models.EdgeChange)

	return graph
}