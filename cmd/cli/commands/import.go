// Package commands provides CLI commands for his-order-tracer
package commands

import (
	"bufio"
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"os"

	"his-order-tracer/internal/adapter"
	"his-order-tracer/internal/storage"
	"his-order-tracer/pkg/models"

	"github.com/spf13/cobra"
)

var (
	flagSourceType string
	flagFilePath   string
	flagDryRun     bool
	flagDBPath     string
)

// ImportCmd represents the import command
var ImportCmd = &cobra.Command{
	Use:   "import",
	Short: "导入HIS操作日志",
	Long: `解析HIS操作日志文件并导入到SQLite数据库。
支持多种日志格式（东软、卫宁等），通过适配器机制扩展。`,
	Example: `  # 导入东软HIS日志
  his-order-tracer import --source-type neusoft --file-path ./logs/neusoft.log

  # 导入卫宁HIS日志（试运行，不写入数据库）
  his-order-tracer import --source-type wing --file-path ./logs/wing.log --dry-run

  # 指定数据库路径
  his-order-tracer import --source-type neusoft --file-path ./logs/neusoft.log --db-path /data/his.db`,
	RunE: runImport,
}

func init() {
	ImportCmd.Flags().StringVar(&flagSourceType, "source-type", "", "日志格式类型 (neusoft|wing|custom)，必填")
	ImportCmd.Flags().StringVar(&flagFilePath, "file-path", "", "日志文件路径，必填")
	ImportCmd.Flags().BoolVar(&flagDryRun, "dry-run", false, "试运行模式，仅解析不写入数据库")
	ImportCmd.Flags().StringVar(&flagDBPath, "db-path", "./data/his-order-tracer.db", "数据库路径")
}

func runImport(cmd *cobra.Command, args []string) error {
	// Validate required flags
	if flagSourceType == "" {
		return fmt.Errorf("缺少必填参数 --source-type (neusoft|wing|custom)")
	}
	if flagFilePath == "" {
		return fmt.Errorf("缺少必填参数 --file-path")
	}

	// Check if source type is valid
	validTypes := map[string]bool{"neusoft": true, "wing": true, "custom": true}
	if !validTypes[flagSourceType] {
		return fmt.Errorf("无效的 --source-type: %s，有效值: neusoft, wing, custom", flagSourceType)
	}

	// Check if file exists
	if _, err := os.Stat(flagFilePath); os.IsNotExist(err) {
		return fmt.Errorf("文件不存在: %s", flagFilePath)
	}

	// Create parser based on source type
	parser := adapter.NewParser(flagSourceType)
	if parser == nil {
		return fmt.Errorf("不支持的日志格式: %s", flagSourceType)
	}

	fmt.Printf("=== 导入HIS操作日志 ===\n")
	fmt.Printf("源类型: %s\n", flagSourceType)
	fmt.Printf("文件路径: %s\n", flagFilePath)
	if flagDryRun {
		fmt.Println("模式: 试运行（不写入数据库）")
	}
	fmt.Println()

	// Parse the log file
	fmt.Println("正在解析日志文件...")

	// Get file size for progress display
	fileInfo, err := os.Stat(flagFilePath)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}
	fileSize := fileInfo.Size()

	// Open the file
	file, err := os.Open(flagFilePath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	// Get line count for progress (first pass)
	fmt.Println("正在统计行数...")
	lineCount, err := countLines(flagFilePath)
	if err != nil {
		return fmt.Errorf("统计行数失败: %w", err)
	}
	fmt.Printf("总行数: %d\n\n", lineCount)

	// Reset file position
	file.Seek(0, 0)

	// Create a progress reader
	reader := &progressReader{
		reader:   file,
		totalSize: fileSize,
	}

	// Parse all lines
	var operations []*models.OperationLog
	lineNum := 0
	processedBytes := int64(0)

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		lineNum++
		line := scanner.Bytes()

		// Skip empty lines
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}

		// Parse the line
		op, err := parser.ParseLine(string(line))
		if err != nil {
			// Skip lines with parse errors (log format might have anomalies)
			continue
		}

		operations = append(operations, op)

		// Update progress
		processedBytes = reader.bytesRead
		progress := float64(processedBytes) / float64(fileSize) * 100
		linesProcessed := len(operations)
		fmt.Printf("\r进度: [%d/%d 行, %.1f%%]", linesProcessed, lineCount, progress)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	fmt.Println()
	fmt.Println()

	if len(operations) == 0 {
		fmt.Println("未解析到任何有效的操作记录")
		return nil
	}

	fmt.Printf("解析成功: %d 条操作记录\n\n", len(operations))

	// Show sample of parsed data
	if len(operations) > 0 {
		fmt.Println("--- 示例数据（前3条）---")
		for i := 0; i < len(operations) && i < 3; i++ {
			op := operations[i]
			fmt.Printf("[%d] %s | %s | %s | 患者: %s | 医嘱: %s\n",
				i+1,
				op.Timestamp,
				op.ActionType,
				op.OperatorID,
				op.PatientID,
				op.OrderID,
			)
		}
		fmt.Println()
	}

	// Dry run mode - don't write to database
	if flagDryRun {
		fmt.Println("试运行模式结束，未写入数据库")
		return nil
	}

	// Write to database
	fmt.Println("正在写入数据库...")

	db, err := storage.NewDB(flagDBPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}
	defer db.Close()

	// Initialize schema if needed
	if err := db.InitSchema(); err != nil {
		return fmt.Errorf("初始化数据库结构失败: %w", err)
	}

	// Start transaction for batch insert
	tx, err := db.BeginTx()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}

	// Rollback flag
	committed := false

	// Insert records in batches
	batchSize := 100
	totalInserted := 0

	for i, op := range operations {
		// Generate ID if not present
		if op.ID == "" {
			op.ID = fmt.Sprintf("op-%d-%d", i, op.Timestamp)
		}

		// Convert to database format
		dbLog := &storage.OperationLog{
			ID:            op.ID,
			PatientID:     op.PatientID,
			DoctorID:      op.DoctorID,
			OrderID:       op.OrderID,
			ActionType:    op.ActionType,
			BeforeContent: toNullString(op.BeforeContent),
			AfterContent:  toNullString(op.AfterContent),
			Timestamp:     op.Timestamp,
			OperatorID:    op.OperatorID,
			StationIP:     toNullString(op.StationIP),
		}

		err := insertOperationLog(tx, dbLog)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("写入第 %d 条记录失败（医嘱ID: %s），已回滚: %w", i+1, op.OrderID, err)
		}

		totalInserted++

		// Commit in batches
		if (i+1)%batchSize == 0 {
			if err := tx.Commit(); err != nil {
				tx.Rollback()
				return fmt.Errorf("提交批次失败，已回滚: %w", err)
			}
			fmt.Printf("已写入: %d / %d 条记录\n", totalInserted, len(operations))

			// Start new transaction
			tx, err = db.BeginTx()
			if err != nil {
				return fmt.Errorf("开始新事务失败: %w", err)
			}
		}
	}

	// Commit remaining records
	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return fmt.Errorf("提交最终批次失败，已回滚: %w", err)
	}
	committed = true

	fmt.Printf("\n导入完成: %d 条记录已写入数据库\n", totalInserted)
	return nil
}

// progressReader wraps a reader and tracks bytes read for progress
type progressReader struct {
	reader     io.Reader
	totalSize int64
	bytesRead int64
}

func (pr *progressReader) Read(p []byte) (n int, err error) {
	n, err = pr.reader.Read(p)
	pr.bytesRead += int64(n)
	return
}

// bufio.Scanner has a default buffer of 64K, we need to increase it for large lines
type scannerAdapter struct {
	file   *os.File
	reader io.Reader
}

func countLines(filePath string) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	buf := make([]byte, 32*1024)
	count := 0
	lineEnd := []byte{'\n'}

	for {
		n, err := file.Read(buf)
		if n > 0 {
			for i := 0; i < n; i++ {
				if bytes.HasPrefix(buf[i:i+1], lineEnd) {
					count++
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return 0, err
		}
	}
	return count, nil
}

// insertOperationLog inserts an operation log into the database
func insertOperationLog(tx *sql.Tx, log *storage.OperationLog) error {
	_, err := tx.Exec(`
		INSERT INTO operation_log (
			id, patient_id, doctor_id, order_id, action_type,
			before_content, after_content, timestamp, operator_id, station_ip
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		log.ID, log.PatientID, log.DoctorID, log.OrderID, log.ActionType,
		log.BeforeContent, log.AfterContent, log.Timestamp, log.OperatorID, log.StationIP,
	)
	return err
}

// toNullString converts a string to sql.NullString
func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}