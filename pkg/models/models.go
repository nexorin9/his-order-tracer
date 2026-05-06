// Package models defines data structures
package models

import "time"

// OperationLog represents a single operation in HIS
// 操作日志：记录每一条HIS操作
type OperationLog struct {
	ID            string `json:"id"`
	PatientID     string `json:"patient_id"`
	DoctorID      string `json:"doctor_id"`
	OrderID       string `json:"order_id"`
	ActionType    string `json:"action_type"`
	BeforeContent string `json:"before_content"`
	AfterContent  string `json:"after_content"`
	Timestamp     string `json:"timestamp"`
	OperatorID    string `json:"operator_id"`
	StationIP     string `json:"station_ip"`
}

// OrderVersion represents a version of an order in the version graph
// 医嘱版本：记录医嘱的版本历史
type OrderVersion struct {
	ID             string `json:"id"`
	OrderID        string `json:"order_id"`
	Version        int    `json:"version"`
	ParentVersionID string `json:"parent_version_id"`
	ActionType     string `json:"action_type"`
	CreatedAt      string `json:"created_at"`
	CreatedBy      string `json:"created_by"`
}

// OrderChangeDetail represents a field-level change between versions
// 变更明细：记录版本间的字段级变更
type OrderChangeDetail struct {
	ID        string `json:"id"`
	VersionID string `json:"version_id"`
	FieldName string `json:"field_name"`
	OldValue  string `json:"old_value"`
	NewValue  string `json:"new_value"`
}

// TimeRange represents a time range for queries
type TimeRange struct {
	Start time.Time
	End   time.Time
}

// ActionType constants
const (
	ActionTypeNew     = "NEW"     // 新增
	ActionTypeModify  = "MODIFY"  // 修改
	ActionTypeStop    = "STOP"    // 停止
	ActionTypeCancel  = "CANCEL"  // 撤销
	ActionTypeReprint = "REPRINT" // 重印
)