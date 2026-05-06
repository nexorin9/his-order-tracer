// Package commands provides CLI commands for his-order-tracer
package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"his-order-tracer/internal/diff"
	"his-order-tracer/internal/storage"
	"his-order-tracer/pkg/models"
	"his-order-tracer/pkg/utils"

	"github.com/spf13/cobra"
)

// ExportCmd represents the export command
var ExportCmd = &cobra.Command{
	Use:   "export",
	Short: "导出查询结果",
	Long: `将查询结果导出为 JSON/TEXT/Markdown 格式。
支持输出到标准输出或文件。`,
	Example: `  # 导出患者的所有操作记录为 JSON
  his-order-tracer export --patient-id P001 --format json

  # 导出为 Markdown 格式并保存到文件
  his-order-tracer export --patient-id P001 --format markdown --output-file report.md

  # 导出指定医嘱的变更历史为 Text
  his-order-tracer export --order-id ORD001 --format text --output-file changes.txt`,
	RunE: runExport,
}

var (
	flagExportPatientID  string
	flagExportDoctorID   string
	flagExportOrderID    string
	flagExportFrom       string
	flagExportTo         string
	flagExportFormat     string
	flagExportOutputFile string
)

func init() {
	ExportCmd.Flags().StringVar(&flagExportPatientID, "patient-id", "", "患者ID")
	ExportCmd.Flags().StringVar(&flagExportDoctorID, "doctor-id", "", "医生ID")
	ExportCmd.Flags().StringVar(&flagExportOrderID, "order-id", "", "医嘱ID")
	ExportCmd.Flags().StringVar(&flagExportFrom, "from", "", "起始时间 (YYYY-MM-DD 或 YYYY-MM-DDTHH:mm:ss)")
	ExportCmd.Flags().StringVar(&flagExportTo, "to", "", "结束时间 (YYYY-MM-DD 或 YYYY-MM-DDTHH:mm:ss)")
	ExportCmd.Flags().StringVar(&flagExportFormat, "format", "json", "输出格式: json, text, markdown")
	ExportCmd.Flags().StringVar(&flagExportOutputFile, "output-file", "", "输出文件路径（省略则输出到标准输出）")
}

func runExport(cmd *cobra.Command, args []string) error {
	// Validate query conditions
	if flagExportPatientID == "" && flagExportDoctorID == "" && flagExportOrderID == "" {
		return fmt.Errorf("请提供查询条件：--patient-id, --doctor-id 或 --order-id")
	}

	// Validate format
	format := strings.ToLower(flagExportFormat)
	if format != "json" && format != "text" && format != "markdown" {
		return fmt.Errorf("不支持的格式: %s，支持的格式: json, text, markdown", flagExportFormat)
	}

	// Get database path from parent command
	dbPath, err := cmd.Flags().GetString("db-path")
	if err != nil {
		dbPath = "./data/his-order-tracer.db"
	}

	// Open database
	db, err := storage.NewDB(dbPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}
	defer db.Close()

	// Query operation logs
	var logs []*storage.OperationLog
	if flagExportOrderID != "" {
		logs, err = db.QueryByOrderID(flagExportOrderID)
	} else if flagExportPatientID != "" {
		var start, end *string
		if flagExportFrom != "" {
			start = &flagExportFrom
		}
		if flagExportTo != "" {
			end = &flagExportTo
		}
		logs, err = db.QueryByPatientID(flagExportPatientID, start, end)
	} else if flagExportDoctorID != "" {
		var start, end *string
		if flagExportFrom != "" {
			start = &flagExportFrom
		}
		if flagExportTo != "" {
			end = &flagExportTo
		}
		logs, err = db.QueryByDoctorID(flagExportDoctorID, start, end)
	}

	if err != nil {
		return fmt.Errorf("查询失败: %w", err)
	}

	if len(logs) == 0 {
		return fmt.Errorf("未找到匹配的操作记录")
	}

	// Convert to VersionNodes
	nodes := convertLogsToNodes(logs)

	// Build version graph for diff
	graph, err := buildGraphFromLogs(logs)
	if err != nil {
		return fmt.Errorf("构建版本图失败: %w", err)
	}

	// Create output based on format
	var output string
	switch format {
	case "json":
		output = formatAsJSON(nodes, logs, flagExportPatientID, flagExportDoctorID, flagExportOrderID)
	case "text":
		output = formatAsText(nodes, logs)
	case "markdown":
		output = formatAsMarkdown(nodes, logs, flagExportPatientID, flagExportDoctorID, flagExportOrderID, graph)
	}

	// Output to file or stdout
	if flagExportOutputFile != "" {
		if err := os.WriteFile(flagExportOutputFile, []byte(output), 0644); err != nil {
			return fmt.Errorf("写入文件失败: %w", err)
		}
		fmt.Printf("已导出到: %s\n", flagExportOutputFile)
	} else {
		fmt.Print(output)
	}

	return nil
}

// convertLogsToNodes converts storage.OperationLog to models.VersionNode
func convertLogsToNodes(logs []*storage.OperationLog) []*models.VersionNode {
	var nodes []*models.VersionNode

	// Group logs by order ID and sort by timestamp
	orderLogs := make(map[string][]*storage.OperationLog)
	for _, log := range logs {
		orderLogs[log.OrderID] = append(orderLogs[log.OrderID], log)
	}

	versionCounters := make(map[string]int)

	for orderID, orderOps := range orderLogs {
		// Sort by timestamp
		sortLogsByTime(orderOps)

		for _, op := range orderOps {
			versionCounters[orderID]++
			version := versionCounters[orderID]

			node := &models.VersionNode{
				ID:         fmt.Sprintf("%s-v%d", orderID, version),
				OrderID:    orderID,
				Version:    version,
				Timestamp:  op.Timestamp,
				ActionType: op.ActionType,
				OperatorID: op.OperatorID,
				PatientID:  op.PatientID,
				DoctorID:   op.DoctorID,
			}
			nodes = append(nodes, node)
		}
	}

	return nodes
}

// buildGraphFromLogs builds a version graph from operation logs
func buildGraphFromLogs(logs []*storage.OperationLog) (*models.VersionGraph, error) {
	graph := models.NewVersionGraph()

	// Group logs by order ID and sort by timestamp
	orderLogs := make(map[string][]*storage.OperationLog)
	for _, log := range logs {
		orderLogs[log.OrderID] = append(orderLogs[log.OrderID], log)
	}

	versionCounters := make(map[string]int)

	for orderID, orderOps := range orderLogs {
		// Sort by timestamp
		sortLogsByTime(orderOps)

		for i, op := range orderOps {
			versionCounters[orderID]++
			version := versionCounters[orderID]

			node := &models.VersionNode{
				ID:         fmt.Sprintf("%s-v%d", orderID, version),
				OrderID:    orderID,
				Version:    version,
				Timestamp:  op.Timestamp,
				ActionType: op.ActionType,
				OperatorID: op.OperatorID,
				PatientID:  op.PatientID,
				DoctorID:   op.DoctorID,
			}

			graph.AddNode(node)

			// Add edge from previous version if exists
			if i > 0 {
				prevVersion := version - 1
				graph.AddEdge(
					fmt.Sprintf("%s-v%d", orderID, prevVersion),
					fmt.Sprintf("%s-v%d", orderID, version),
					models.EdgeChange,
				)
			}
		}
	}

	return graph, nil
}

// sortLogsByTime sorts operation logs by timestamp
func sortLogsByTime(ops []*storage.OperationLog) {
	for i := 0; i < len(ops)-1; i++ {
		for j := i + 1; j < len(ops); j++ {
			if ops[i].Timestamp > ops[j].Timestamp {
				ops[i], ops[j] = ops[j], ops[i]
			}
		}
	}
}

// formatAsJSON formats results as JSON
func formatAsJSON(nodes []*models.VersionNode, logs []*storage.OperationLog, patientID, doctorID, orderID string) string {
	type ExportRecord struct {
		ID         string `json:"id"`
		OrderID    string `json:"order_id"`
		Version    int    `json:"version"`
		Timestamp  string `json:"timestamp"`
		ActionType string `json:"action_type"`
		OperatorID string `json:"operator_id"`
		PatientID  string `json:"patient_id"`
		DoctorID   string `json:"doctor_id"`
		Changes    struct {
			Before string `json:"before_content,omitempty"`
			After  string `json:"after_content,omitempty"`
		} `json:"changes"`
	}

	type ExportResult struct {
		QueryCondition struct {
			PatientID string `json:"patient_id,omitempty"`
			DoctorID  string `json:"doctor_id,omitempty"`
			OrderID   string `json:"order_id,omitempty"`
		} `json:"query_condition"`
		ExportedAt string         `json:"exported_at"`
		TotalCount int            `json:"total_count"`
		Records     []ExportRecord `json:"records"`
	}

	result := ExportResult{}
	result.ExportedAt = time.Now().Format(time.RFC3339)
	result.TotalCount = len(nodes)
	result.QueryCondition.PatientID = patientID
	result.QueryCondition.DoctorID = doctorID
	result.QueryCondition.OrderID = orderID

	// Create log map for quick lookup
	logMap := make(map[string]*storage.OperationLog)
	for _, log := range logs {
		key := log.OrderID + "-" + log.Timestamp
		logMap[key] = log
	}

	for _, node := range nodes {
		rec := ExportRecord{
			ID:         node.ID,
			OrderID:    node.OrderID,
			Version:    node.Version,
			Timestamp:  node.Timestamp,
			ActionType: node.ActionType,
			OperatorID: node.OperatorID,
			PatientID:  node.PatientID,
			DoctorID:   node.DoctorID,
		}
		key := node.OrderID + "-" + node.Timestamp
		if log, ok := logMap[key]; ok {
			rec.Changes.Before = log.BeforeContent.String
			rec.Changes.After = log.AfterContent.String
		}
		result.Records = append(result.Records, rec)
	}

	jsonBytes, _ := json.MarshalIndent(result, "", "  ")
	return string(jsonBytes)
}

// formatAsText formats results as plain text
func formatAsText(nodes []*models.VersionNode, logs []*storage.OperationLog) string {
	var sb strings.Builder

	sb.WriteString("========================================\n")
	sb.WriteString("       医嘱操作记录导出\n")
	sb.WriteString("========================================\n")
	sb.WriteString(fmt.Sprintf("导出时间: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("记录总数: %d\n", len(nodes)))
	sb.WriteString("========================================\n\n")

	// Create log map for quick lookup
	logMap := make(map[string]*storage.OperationLog)
	for _, log := range logs {
		key := log.OrderID + "-" + log.Timestamp
		logMap[key] = log
	}

	for i, node := range nodes {
		sb.WriteString(fmt.Sprintf("[%d] %s | v%d | %s\n", i+1, node.OrderID, node.Version, node.Timestamp))
		sb.WriteString(fmt.Sprintf("    操作类型: %s | 操作人: %s\n", node.ActionType, node.OperatorID))
		sb.WriteString(fmt.Sprintf("    患者: %s | 医生: %s\n", node.PatientID, node.DoctorID))

		// Show changes if available
		key := node.OrderID + "-" + node.Timestamp
		if log, ok := logMap[key]; ok {
			if log.BeforeContent.String != "" || log.AfterContent.String != "" {
				sb.WriteString("    --- 变更内容 ---\n")
				if log.BeforeContent.String != "" {
					sb.WriteString(fmt.Sprintf("    [修改前]\n%s\n", indentText(log.BeforeContent.String, 4)))
				}
				if log.AfterContent.String != "" {
					sb.WriteString(fmt.Sprintf("    [修改后]\n%s\n", indentText(log.AfterContent.String, 4)))
				}
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// indentText adds indentation to text
func indentText(text string, spaces int) string {
	indent := strings.Repeat(" ", spaces)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = indent + line
	}
	return strings.Join(lines, "\n")
}

// formatAsMarkdown formats results as Markdown
func formatAsMarkdown(nodes []*models.VersionNode, logs []*storage.OperationLog, patientID, doctorID, orderID string, graph *models.VersionGraph) string {
	var sb strings.Builder

	sb.WriteString("# 医嘱操作记录导出报告\n\n")

	sb.WriteString("## 查询条件\n\n")
	if patientID != "" {
		sb.WriteString(fmt.Sprintf("- **患者ID**: %s\n", patientID))
	}
	if doctorID != "" {
		sb.WriteString(fmt.Sprintf("- **医生ID**: %s\n", doctorID))
	}
	if orderID != "" {
		sb.WriteString(fmt.Sprintf("- **医嘱ID**: %s\n", orderID))
	}
	sb.WriteString(fmt.Sprintf("- **导出时间**: %s\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("- **记录总数**: %d\n\n", len(nodes)))

	sb.WriteString("## 操作记录\n\n")

	// Create log map for quick lookup
	logMap := make(map[string]*storage.OperationLog)
	for _, log := range logs {
		key := log.OrderID + "-" + log.Timestamp
		logMap[key] = log
	}

	colorEnabled := utils.IsColorEnabled()
	differ := diff.NewDiffer(colorEnabled)

	for i, node := range nodes {
		sb.WriteString(fmt.Sprintf("### [%d] %s (v%d)\n\n", i+1, node.OrderID, node.Version))
		sb.WriteString(fmt.Sprintf("| 字段 | 值 |\n"))
		sb.WriteString(fmt.Sprintf("|------|----|\n"))
		sb.WriteString(fmt.Sprintf("| 时间 | %s |\n", node.Timestamp))
		sb.WriteString(fmt.Sprintf("| 操作类型 | %s |\n", node.ActionType))
		sb.WriteString(fmt.Sprintf("| 操作人 | %s |\n", node.OperatorID))
		sb.WriteString(fmt.Sprintf("| 患者ID | %s |\n", node.PatientID))
		sb.WriteString(fmt.Sprintf("| 医生ID | %s |\n", node.DoctorID))

		// Show changes if available
		key := node.OrderID + "-" + node.Timestamp
		if log, ok := logMap[key]; ok {
			if log.BeforeContent.String != "" || log.AfterContent.String != "" {
				sb.WriteString("\n#### 变更内容\n\n")
				if log.BeforeContent.String != "" {
					sb.WriteString("**修改前:**\n```\n" + log.BeforeContent.String + "\n```\n\n")
				}
				if log.AfterContent.String != "" {
					sb.WriteString("**修改后:**\n```\n" + log.AfterContent.String + "\n```\n\n")
				}

				// Add diff if both before and after exist
				if log.BeforeContent.String != "" && log.AfterContent.String != "" {
					d, err := differ.GenerateDiff(log.BeforeContent.String, log.AfterContent.String, node.OrderID)
					if err == nil {
						sb.WriteString("**Diff:**\n```\n" + differ.FormatOutput(d) + "```\n\n")
					}
				}
			}
		}
		sb.WriteString("---\n\n")
	}

	// Add version graph view if we have graph data
	if graph != nil && graph.GetNodeCount() > 0 {
		sb.WriteString("## 版本图视图\n\n")
		vd := diff.NewVersionDiff(colorEnabled)
		if output, err := vd.GraphView(graph, orderID); err == nil {
			sb.WriteString("```\n" + output + "\n```\n\n")
		}
	}

	return sb.String()
}