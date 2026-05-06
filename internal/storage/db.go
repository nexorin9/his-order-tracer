// Package storage provides SQLite storage for operation logs
package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// Ensure sql package is used (for sql.NullString)
var _ = sql.NullString{}

// DB holds the database connection
type DB struct {
	conn *sql.DB
}

// GlobalDB 全局数据库实例
var GlobalDB *DB

// GetDB 获取全局数据库实例
func GetDB() *DB {
	return GlobalDB
}

// SetDB 设置全局数据库实例
func SetDB(db *DB) {
	GlobalDB = db
}

// NewDB creates a new database connection
func NewDB(dbPath string) (*DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据库目录失败: %w", err)
	}

	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// Test connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	return &DB{conn: conn}, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// InitSchema initializes the database schema
func (db *DB) InitSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS operation_log (
		id TEXT PRIMARY KEY,
		patient_id TEXT NOT NULL,
		doctor_id TEXT NOT NULL,
		order_id TEXT NOT NULL,
		action_type TEXT NOT NULL,
		before_content TEXT,
		after_content TEXT,
		timestamp TEXT NOT NULL,
		operator_id TEXT NOT NULL,
		station_ip TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_operation_log_patient ON operation_log(patient_id);
	CREATE INDEX IF NOT EXISTS idx_operation_log_order ON operation_log(order_id);
	CREATE INDEX IF NOT EXISTS idx_operation_log_doctor ON operation_log(doctor_id);
	CREATE INDEX IF NOT EXISTS idx_operation_log_timestamp ON operation_log(timestamp);

	CREATE TABLE IF NOT EXISTS order_version (
		id TEXT PRIMARY KEY,
		order_id TEXT NOT NULL,
		version INTEGER NOT NULL,
		parent_version_id TEXT,
		action_type TEXT NOT NULL,
		created_at TEXT NOT NULL,
		created_by TEXT NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_order_version_order ON order_version(order_id);
	CREATE UNIQUE INDEX IF NOT EXISTS idx_order_version_unique ON order_version(order_id, version);

	CREATE TABLE IF NOT EXISTS order_change_detail (
		id TEXT PRIMARY KEY,
		version_id TEXT NOT NULL,
		field_name TEXT NOT NULL,
		old_value TEXT,
		new_value TEXT,
		FOREIGN KEY (version_id) REFERENCES order_version(id)
	);
	`

	_, err := db.conn.Exec(schema)
	if err != nil {
		return fmt.Errorf("初始化表结构失败: %w", err)
	}
	return nil
}

// BeginTx starts a transaction
func (db *DB) BeginTx() (*sql.Tx, error) {
	return db.conn.Begin()
}

// QueryByOrderID queries operation logs by order ID
func (db *DB) QueryByOrderID(orderID string) ([]*OperationLog, error) {
	rows, err := db.conn.Query(`
		SELECT id, patient_id, doctor_id, order_id, action_type,
		       before_content, after_content, timestamp, operator_id, station_ip
		FROM operation_log
		WHERE order_id = ?
		ORDER BY timestamp ASC`, orderID)
	if err != nil {
		return nil, fmt.Errorf("查询医嘱日志失败: %w", err)
	}
	defer rows.Close()

	return scanOperationLogs(rows)
}

// QueryByPatientID queries operation logs by patient ID within optional time range
func (db *DB) QueryByPatientID(patientID string, startTime, endTime *string) ([]*OperationLog, error) {
	var args []interface{}
	query := `SELECT id, patient_id, doctor_id, order_id, action_type,
		       before_content, after_content, timestamp, operator_id, station_ip
		FROM operation_log WHERE patient_id = ?`
	args = append(args, patientID)

	if startTime != nil {
		query += ` AND timestamp >= ?`
		args = append(args, *startTime)
	}
	if endTime != nil {
		query += ` AND timestamp <= ?`
		args = append(args, *endTime)
	}
	query += ` ORDER BY timestamp ASC`

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询患者日志失败: %w", err)
	}
	defer rows.Close()

	return scanOperationLogs(rows)
}

// QueryByDoctorID queries operation logs by doctor ID within optional time range
func (db *DB) QueryByDoctorID(doctorID string, startTime, endTime *string) ([]*OperationLog, error) {
	var args []interface{}
	query := `SELECT id, patient_id, doctor_id, order_id, action_type,
		       before_content, after_content, timestamp, operator_id, station_ip
		FROM operation_log WHERE doctor_id = ?`
	args = append(args, doctorID)

	if startTime != nil {
		query += ` AND timestamp >= ?`
		args = append(args, *startTime)
	}
	if endTime != nil {
		query += ` AND timestamp <= ?`
		args = append(args, *endTime)
	}
	query += ` ORDER BY timestamp ASC`

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询医生日志失败: %w", err)
	}
	defer rows.Close()

	return scanOperationLogs(rows)
}

// QueryByTimeRange queries operation logs within a time range
func (db *DB) QueryByTimeRange(startTime, endTime string) ([]*OperationLog, error) {
	rows, err := db.conn.Query(`
		SELECT id, patient_id, doctor_id, order_id, action_type,
		       before_content, after_content, timestamp, operator_id, station_ip
		FROM operation_log
		WHERE timestamp >= ? AND timestamp <= ?
		ORDER BY timestamp ASC`, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("按时间范围查询失败: %w", err)
	}
	defer rows.Close()

	return scanOperationLogs(rows)
}

// QueryAllOrders queries all unique order IDs with pagination for large-scale
func (db *DB) QueryAllOrders(offset, limit int) ([]string, int, error) {
	var total int
	err := db.conn.QueryRow(`SELECT COUNT(DISTINCT order_id) FROM operation_log`).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("统计医嘱数量失败: %w", err)
	}

	rows, err := db.conn.Query(`
		SELECT DISTINCT order_id FROM operation_log
		ORDER BY order_id LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("查询医嘱列表失败: %w", err)
	}
	defer rows.Close()

	var orderIDs []string
	for rows.Next() {
		var orderID string
		if err := rows.Scan(&orderID); err != nil {
			return nil, 0, fmt.Errorf("扫描医嘱ID失败: %w", err)
		}
		orderIDs = append(orderIDs, orderID)
	}
	return orderIDs, total, nil
}

// OperationLog is the database row type for operation_log table
type OperationLog struct {
	ID            string
	PatientID     string
	DoctorID      string
	OrderID       string
	ActionType    string
	BeforeContent sql.NullString
	AfterContent  sql.NullString
	Timestamp     string
	OperatorID    string
	StationIP     sql.NullString
}

func scanOperationLogs(rows *sql.Rows) ([]*OperationLog, error) {
	var logs []*OperationLog
	for rows.Next() {
		var log OperationLog
		err := rows.Scan(
			&log.ID, &log.PatientID, &log.DoctorID, &log.OrderID, &log.ActionType,
			&log.BeforeContent, &log.AfterContent, &log.Timestamp, &log.OperatorID, &log.StationIP,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描日志行失败: %w", err)
		}
		logs = append(logs, &log)
	}
	return logs, nil
}