// Package models API request and response data structures
package models

import "time"

// QueryRequest 查询请求参数
type QueryRequest struct {
	PatientID string     `form:"patient_id"`
	DoctorID  string     `form:"doctor_id"`
	OrderID   string     `form:"order_id"`
	From      *time.Time `form:"from"`
	To        *time.Time `form:"to"`
	Page      int        `form:"page,default=1"`
	PageSize  int        `form:"page_size,default=20"`
}

// Validate 验证查询参数
func (r *QueryRequest) Validate() error {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 || r.PageSize > 100 {
		r.PageSize = 20
	}
	return nil
}

// DiffRequest 版本对比请求参数
type DiffRequest struct {
	OrderID      string `form:"order_id" uri:"order_id"`
	FromVersion  int    `form:"from_version"`
	ToVersion    int    `form:"to_version"`
}

// ExportRequest 导出请求参数
type ExportRequest struct {
	PatientID string     `form:"patient_id"`
	DoctorID  string     `form:"doctor_id"`
	OrderID   string     `form:"order_id"`
	From      *time.Time `form:"from"`
	To        *time.Time `form:"to"`
	Format    string     `form:"format,default=json"`
}

// BaseResponse 基础响应结构
type BaseResponse struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message"`
}

// HealthResponse 健康检查响应
type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	DBStatus  string `json:"db_status"`
	DiskStatus string `json:"disk_status,omitempty"`
}

// QueryResponse 查询响应
type QueryResponse struct {
	Items    []*OperationLogDTO `json:"items"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}

// DiffResponse 版本对比响应
type DiffResponse struct {
	OrderID  string          `json:"order_id"`
	Versions []*OrderVersionDTO `json:"versions"`
	Diff     string          `json:"diff,omitempty"`
}

// ExportResponse 导出响应
type ExportResponse struct {
	Format   string `json:"format"`
	Content  string `json:"content"`
	FileName string `json:"file_name,omitempty"`
}

// ErrorResponse 错误响应
type ErrorResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// OperationLogDTO 操作日志数据传输对象
type OperationLogDTO struct {
	ID            string    `json:"id"`
	PatientID     string    `json:"patient_id"`
	DoctorID      string    `json:"doctor_id"`
	OrderID       string    `json:"order_id"`
	ActionType    string    `json:"action_type"`
	BeforeContent string    `json:"before_content,omitempty"`
	AfterContent  string    `json:"after_content,omitempty"`
	Timestamp     time.Time `json:"timestamp"`
	OperatorID    string    `json:"operator_id"`
	StationIP     string    `json:"station_ip,omitempty"`
}

// OrderVersionDTO 医嘱版本数据传输对象
type OrderVersionDTO struct {
	Version   int       `json:"version"`
	ActionType string   `json:"action_type"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by"`
	Content   string    `json:"content,omitempty"`
}
