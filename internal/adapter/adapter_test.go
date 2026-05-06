package adapter

import (
	"os"
	"testing"

	"his-order-tracer/pkg/models"
)

func TestNeusoftParser_ParseLine(t *testing.T) {
	parser := NewNeusoftParser()

	tests := []struct {
		name    string
		line    string
		wantErr bool
		check   func(*models.OperationLog)
	}{
		{
			name:    "正常解析NEW操作",
			line:    "LOG001|P1001|D001|ORD001|NEW|||D001|192.168.1.10|2024-01-15 08:30:00",
			wantErr: false,
			check: func(log *models.OperationLog) {
				if log.ID != "LOG001" {
					t.Errorf("ID = %s, want LOG001", log.ID)
				}
				if log.PatientID != "P1001" {
					t.Errorf("PatientID = %s, want P1001", log.PatientID)
				}
				if log.ActionType != "NEW" {
					t.Errorf("ActionType = %s, want NEW", log.ActionType)
				}
			},
		},
		{
			name:    "正常解析MODIFY操作",
			line:    "LOG002|P1001|D001|ORD001|MODIFY|剂量:50mg|剂量:75mg|D001|192.168.1.10|2024-01-15 09:15:00",
			wantErr: false,
			check: func(log *models.OperationLog) {
				if log.ActionType != "MODIFY" {
					t.Errorf("ActionType = %s, want MODIFY", log.ActionType)
				}
				if log.BeforeContent != "剂量:50mg" {
					t.Errorf("BeforeContent = %s, want 剂量:50mg", log.BeforeContent)
				}
				if log.AfterContent != "剂量:75mg" {
					t.Errorf("AfterContent = %s, want 剂量:75mg", log.AfterContent)
				}
			},
		},
		{
			name:    "正常解析STOP操作",
			line:    "LOG003|P1002|D002|ORD002|STOP|||D002|192.168.1.11|2024-01-15 10:00:00",
			wantErr: false,
			check: func(log *models.OperationLog) {
				if log.ActionType != "STOP" {
					t.Errorf("ActionType = %s, want STOP", log.ActionType)
				}
			},
		},
		{
			name:    "字段不足返回错误",
			line:    "LOG001|P1001|D001|ORD001|NEW",
			wantErr: true,
			check:   nil,
		},
		{
			name:    "空行跳过（通过Parse处理）",
			line:    "",
			wantErr: true,
			check:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := parser.ParseLine(tt.line)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseLine() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.check != nil {
				tt.check(log)
			}
		})
	}
}

func TestNeusoftParser_Parse(t *testing.T) {
	parser := NewNeusoftParser()

	// 创建临时测试文件
	tmpFile, err := os.CreateTemp("", "neusoft_test_*.log")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// 写入测试数据
	testData := `LOG001|P1001|D001|ORD001|NEW|||D001|192.168.1.10|2024-01-15 08:30:00
LOG002|P1001|D001|ORD001|MODIFY|剂量:50mg|剂量:75mg|D001|192.168.1.10|2024-01-15 09:15:00
LOG003|P1002|D002|ORD002|STOP|||D002|192.168.1.11|2024-01-15 10:00:00`
	if _, err := tmpFile.WriteString(testData); err != nil {
		t.Fatalf("写入测试数据失败: %v", err)
	}
	tmpFile.Close()

	logs, err := parser.Parse(tmpFile.Name())
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(logs) != 3 {
		t.Errorf("解析得到 %d 条记录, want 3", len(logs))
	}

	// 验证第一条
	if logs[0].ID != "LOG001" {
		t.Errorf("第一条 ID = %s, want LOG001", logs[0].ID)
	}
	if logs[0].ActionType != "NEW" {
		t.Errorf("第一条 ActionType = %s, want NEW", logs[0].ActionType)
	}

	// 验证第二条
	if logs[1].BeforeContent != "剂量:50mg" {
		t.Errorf("第二条 BeforeContent = %s, want 剂量:50mg", logs[1].BeforeContent)
	}
}

func TestWingParser_ParseLine(t *testing.T) {
	parser := NewWingParser()

	tests := []struct {
		name    string
		line    string
		wantErr bool
		check   func(*models.OperationLog)
	}{
		{
			name:    "正常解析NEW操作",
			line:    "LOG101,2024-01-15 08:30:00,P2001,W001,W002,NEW,,,W002,10.0.0.10",
			wantErr: false,
			check: func(log *models.OperationLog) {
				if log.ID != "LOG101" {
					t.Errorf("ID = %s, want LOG101", log.ID)
				}
				if log.PatientID != "P2001" {
					t.Errorf("PatientID = %s, want P2001", log.PatientID)
				}
				if log.OrderID != "W001" {
					t.Errorf("OrderID = %s, want W001", log.OrderID)
				}
				if log.DoctorID != "W002" {
					t.Errorf("DoctorID = %s, want W002", log.DoctorID)
				}
				if log.ActionType != "NEW" {
					t.Errorf("ActionType = %s, want NEW", log.ActionType)
				}
			},
		},
		{
			name:    "正常解析MODIFY操作",
			line:    "LOG102,2024-01-15 09:00:00,P2001,W001,W002,MODIFY,剂量:50mg,剂量:100mg,W002,10.0.0.10",
			wantErr: false,
			check: func(log *models.OperationLog) {
				if log.ActionType != "MODIFY" {
					t.Errorf("ActionType = %s, want MODIFY", log.ActionType)
				}
				if log.BeforeContent != "剂量:50mg" {
					t.Errorf("BeforeContent = %s, want 剂量:50mg", log.BeforeContent)
				}
				if log.AfterContent != "剂量:100mg" {
					t.Errorf("AfterContent = %s, want 剂量:100mg", log.AfterContent)
				}
			},
		},
		{
			name:    "正常解析STOP操作",
			line:    "LOG103,2024-01-15 10:00:00,P2002,W002,W003,STOP,,,W003,10.0.0.11",
			wantErr: false,
			check: func(log *models.OperationLog) {
				if log.ActionType != "STOP" {
					t.Errorf("ActionType = %s, want STOP", log.ActionType)
				}
				if log.PatientID != "P2002" {
					t.Errorf("PatientID = %s, want P2002", log.PatientID)
				}
			},
		},
		{
			name:    "字段不足返回错误",
			line:    "LOG101,2024-01-15 08:30:00,P2001",
			wantErr: true,
			check:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := parser.ParseLine(tt.line)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseLine() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.check != nil {
				tt.check(log)
			}
		})
	}
}

func TestWingParser_Parse(t *testing.T) {
	parser := NewWingParser()

	// 创建临时测试文件
	tmpFile, err := os.CreateTemp("", "wing_test_*.log")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// 写入测试数据
	testData := `LOG101,2024-01-15 08:30:00,P2001,W001,W002,NEW,,,W002,10.0.0.10
LOG102,2024-01-15 09:00:00,P2001,W001,W002,MODIFY,剂量:50mg,剂量:100mg,W002,10.0.0.10`
	if _, err := tmpFile.WriteString(testData); err != nil {
		t.Fatalf("写入测试数据失败: %v", err)
	}
	tmpFile.Close()

	logs, err := parser.Parse(tmpFile.Name())
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if len(logs) != 2 {
		t.Errorf("解析得到 %d 条记录, want 2", len(logs))
	}

	if logs[0].Timestamp != "2024-01-15 08:30:00" {
		t.Errorf("第一条 Timestamp = %s, want 2024-01-15 08:30:00", logs[0].Timestamp)
	}
	if logs[0].PatientID != "P2001" {
		t.Errorf("第一条 PatientID = %s, want P2001", logs[0].PatientID)
	}
	if logs[1].BeforeContent != "剂量:50mg" {
		t.Errorf("第二条 BeforeContent = %s, want 剂量:50mg", logs[1].BeforeContent)
	}
}

func TestNewParser(t *testing.T) {
	// 测试工厂函数创建正确类型的解析器
	neusoftParser, err := NewParser("neusoft")
	if err != nil {
		t.Fatalf("NewParser(neusoft) error = %v", err)
	}
	if neusoftParser == nil {
		t.Fatal("NewParser(neusoft) returned nil")
	}

	wingParser, err := NewParser("wing")
	if err != nil {
		t.Fatalf("NewParser(wing) error = %v", err)
	}
	if wingParser == nil {
		t.Fatal("NewParser(wing) returned nil")
	}

	// 测试未知厂商返回错误
	_, err = NewParser("unknown")
	if err == nil {
		t.Error("NewParser(unknown) should return error")
	}
}

func TestListSupportedVendors(t *testing.T) {
	vendors := ListSupportedVendors()
	if len(vendors) < 2 {
		t.Errorf("ListSupportedVendors() returned %d vendors, want at least 2", len(vendors))
	}

	// 检查是否包含已注册的厂商
	found := false
	for _, v := range vendors {
		if v == "neusoft" {
			found = true
			break
		}
	}
	if !found {
		t.Error("ListSupportedVendors() should include 'neusoft'")
	}
}