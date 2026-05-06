-- HIS Order Tracer Database Schema
-- 医嘱操作溯源数据库表结构

-- 操作日志表：记录每一条HIS操作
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

-- 操作日志索引
CREATE INDEX IF NOT EXISTS idx_operation_log_patient ON operation_log(patient_id);
CREATE INDEX IF NOT EXISTS idx_operation_log_order ON operation_log(order_id);
CREATE INDEX IF NOT EXISTS idx_operation_log_doctor ON operation_log(doctor_id);
CREATE INDEX IF NOT EXISTS idx_operation_log_timestamp ON operation_log(timestamp);

-- 医嘱版本表：记录医嘱的版本历史
CREATE TABLE IF NOT EXISTS order_version (
    id TEXT PRIMARY KEY,
    order_id TEXT NOT NULL,
    version INTEGER NOT NULL,
    parent_version_id TEXT,
    action_type TEXT NOT NULL,
    created_at TEXT NOT NULL,
    created_by TEXT NOT NULL
);

-- 医嘱版本索引
CREATE INDEX IF NOT EXISTS idx_order_version_order ON order_version(order_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_order_version_unique ON order_version(order_id, version);

-- 变更明细表：记录版本间的字段级变更
CREATE TABLE IF NOT EXISTS order_change_detail (
    id TEXT PRIMARY KEY,
    version_id TEXT NOT NULL,
    field_name TEXT NOT NULL,
    old_value TEXT,
    new_value TEXT,
    FOREIGN KEY (version_id) REFERENCES order_version(id)
);

-- 变更明细索引
CREATE INDEX IF NOT EXISTS idx_order_change_detail_version ON order_change_detail(version_id);