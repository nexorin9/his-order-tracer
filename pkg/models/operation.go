package models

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
