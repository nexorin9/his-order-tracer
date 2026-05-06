package adapter

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"his-order-tracer/pkg/models"
)

// NeusoftParser parses Neusoft HIS operation logs
type NeusoftParser struct{}

func NewNeusoftParser() Parser {
	return &NeusoftParser{}
}

// Parse reads a Neusoft HIS log file and returns operation logs
func (p *NeusoftParser) Parse(filePath string) ([]*models.OperationLog, error) {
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
			// Skip invalid lines but continue processing
			continue
		}
		logs = append(logs, log)
	}
	return logs, nil
}

// ParseLine parses a single line of Neusoft HIS log
// Format: TIMESTAMP|PATIENT_ID|DOCTOR_ID|ORDER_ID|ACTION_TYPE|BEFORE|AFTER|OPERATOR_ID|STATION_IP
func (p *NeusoftParser) ParseLine(line string) (*models.OperationLog, error) {
	fields := strings.Split(line, "|")
	if len(fields) < 9 {
		return nil, fmt.Errorf("字段数量不足: %d", len(fields))
	}
	return &models.OperationLog{
		ID:            fields[0],
		PatientID:     fields[1],
		DoctorID:      fields[2],
		OrderID:       fields[3],
		ActionType:    fields[4],
		BeforeContent: fields[5],
		AfterContent:  fields[6],
		Timestamp:     fields[7],
		OperatorID:    fields[8],
		StationIP:     fields[9],
	}, nil
}
