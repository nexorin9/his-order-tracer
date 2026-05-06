package adapter

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"his-order-tracer/pkg/models"
)

// WingParser parses Wing (卫宁) HIS operation logs
type WingParser struct{}

func NewWingParser() Parser {
	return &WingParser{}
}

// Parse reads a Wing HIS log file and returns operation logs
func (p *WingParser) Parse(filePath string) ([]*models.OperationLog, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	var logs []*models.OperationLog
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		log, err := p.ParseLine(line)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}
	return logs, nil
}

// ParseLine parses a single line of Wing HIS log
// Format: ID,TIMESTAMP,PATIENT_ID,ORDER_ID,DOCTOR_ID,ACTION,BEFORE_CONTENT,AFTER_CONTENT,OPERATOR,STATION
func (p *WingParser) ParseLine(line string) (*models.OperationLog, error) {
	fields := strings.Split(line, ",")
	if len(fields) < 10 {
		return nil, fmt.Errorf("字段数量不足: %d", len(fields))
	}
	return &models.OperationLog{
		ID:            fields[0],
		Timestamp:     fields[1],
		PatientID:     fields[2],
		OrderID:       fields[3],
		DoctorID:      fields[4],
		ActionType:    fields[5],
		BeforeContent: fields[6],
		AfterContent:  fields[7],
		OperatorID:    fields[8],
		StationIP:     fields[9],
	}, nil
}
