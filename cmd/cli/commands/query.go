// Package commands provides CLI commands for his-order-tracer
package commands

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"his-order-tracer/internal/diff"
	"his-order-tracer/internal/engine"
	"his-order-tracer/internal/storage"
	"his-order-tracer/pkg/models"
	"his-order-tracer/pkg/utils"

	"github.com/spf13/cobra"
)

// pageSize is the number of results per page
const pageSize = 20

// QueryCmd represents the query command
var QueryCmd = &cobra.Command{
	Use:   "query",
	Short: "查询医嘱操作记录",
	Long: `按患者ID、医生ID、医嘱ID或时间范围查询医嘱操作记录。
支持分页浏览、变更对比和图视图展示。`,
	Example: `  # 按患者ID查询
  his-order-tracer query --patient-id P001

  # 按医生ID查询（最近7天）
  his-order-tracer query --doctor-id D001 --from 2024-01-01 --to 2024-01-07

  # 按医嘱ID查询并显示版本图
  his-order-tracer query --order-id ORD001 --graph

  # 交互式浏览模式
  his-order-tracer query --patient-id P001 --interactive`,
	RunE: runQuery,
}

var (
	flagPatientID  string
	flagDoctorID   string
	flagOrderID    string
	flagFrom       string
	flagTo         string
	flagGraph      bool
	flagInteractive bool
	flagPage       int
)

func init() {
	QueryCmd.Flags().StringVar(&flagPatientID, "patient-id", "", "患者ID")
	QueryCmd.Flags().StringVar(&flagDoctorID, "doctor-id", "", "医生ID")
	QueryCmd.Flags().StringVar(&flagOrderID, "order-id", "", "医嘱ID")
	QueryCmd.Flags().StringVar(&flagFrom, "from", "", "起始时间 (YYYY-MM-DD 或 YYYY-MM-DDTHH:mm:ss)")
	QueryCmd.Flags().StringVar(&flagTo, "to", "", "结束时间 (YYYY-MM-DD 或 YYYY-MM-DDTHH:mm:ss)")
	QueryCmd.Flags().BoolVar(&flagGraph, "graph", false, "显示版本图视图")
	QueryCmd.Flags().BoolVarP(&flagInteractive, "interactive", "i", false, "交互式浏览模式")
	QueryCmd.Flags().IntVarP(&flagPage, "page", "p", 1, "页码 (从1开始)")
}

func runQuery(cmd *cobra.Command, args []string) error {
	// Validate that at least one query condition is provided
	if flagPatientID == "" && flagDoctorID == "" && flagOrderID == "" {
		return fmt.Errorf("请提供查询条件：--patient-id, --doctor-id 或 --order-id")
	}

	// Get database path from parent command
	dbPath, err := cmd.Flags().GetString("db-path")
	if err != nil {
		dbPath = "./data/his-order-tracer.db"
	}

	// Parse time range
	var timeRange *engine.TimeRange
	if flagFrom != "" || flagTo != "" {
		timeRange = &engine.TimeRange{}
		if flagFrom != "" {
			t, err := parseTime(flagFrom)
			if err != nil {
				return fmt.Errorf("解析起始时间失败: %w", err)
			}
			timeRange.Start = t
		}
		if flagTo != "" {
			t, err := parseTime(flagTo)
			if err != nil {
				return fmt.Errorf("解析结束时间失败: %w", err)
			}
			timeRange.End = t
		}
	}

	// Open database
	db, err := storage.NewDB(dbPath)
	if err != nil {
		return fmt.Errorf("打开数据库失败: %w", err)
	}
	defer db.Close()

	// Query operation logs
	var logs []*storage.OperationLog
	if flagOrderID != "" {
		logs, err = db.QueryByOrderID(flagOrderID)
	} else if flagPatientID != "" {
		var start, end *string
		if flagFrom != "" {
			start = &flagFrom
		}
		if flagTo != "" {
			end = &flagTo
		}
		logs, err = db.QueryByPatientID(flagPatientID, start, end)
	} else if flagDoctorID != "" {
		var start, end *string
		if flagFrom != "" {
			start = &flagFrom
		}
		if flagTo != "" {
			end = &flagTo
		}
		logs, err = db.QueryByDoctorID(flagDoctorID, start, end)
	}

	if err != nil {
		return fmt.Errorf("查询失败: %w", err)
	}

	if len(logs) == 0 {
		fmt.Println("未找到匹配的操作记录")
		return nil
	}

	// Convert to VersionNodes for the query engine
	nodes := convertToVersionNodes(logs)

	// Build a version graph from the logs
	graph, err := buildVersionGraph(logs)
	if err != nil {
		return fmt.Errorf("构建版本图失败: %w", err)
	}

	// Create query engine
	queryEngine := engine.NewQueryEngine(graph)

	// Create version diff for output
	colorEnabled := utils.IsColorEnabled()
	versionDiff := diff.NewVersionDiff(colorEnabled)

	// Filter nodes based on query type
	var filteredNodes []*models.VersionNode
	if flagOrderID != "" {
		filteredNodes, _ = queryEngine.QueryByOrderID(flagOrderID)
	} else if flagPatientID != "" {
		filteredNodes, _ = queryEngine.QueryByPatientID(flagPatientID, timeRange)
	} else if flagDoctorID != "" {
		filteredNodes, _ = queryEngine.QueryByDoctorID(flagDoctorID, timeRange)
	}

	if len(filteredNodes) == 0 {
		fmt.Println("未找到匹配的操作记录")
		return nil
	}

	// If graph view is requested
	if flagGraph {
		return showGraphView(versionDiff, graph, filteredNodes)
	}

	// If interactive mode is requested
	if flagInteractive {
		return interactiveBrowse(filteredNodes, versionDiff, logs)
	}

	// Normal paginated output
	return paginatedOutput(filteredNodes, versionDiff, nodes, logs)
}

// parseTime parses time string in various formats
func parseTime(s string) (time.Time, error) {
	formats := []string{
		"2006-01-02",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		time.RFC3339,
	}
	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析时间: %s", s)
}

// convertToVersionNodes converts operation logs to version nodes
func convertToVersionNodes(logs []*storage.OperationLog) []*models.VersionNode {
	var nodes []*models.VersionNode
	seen := make(map[string]bool)

	for _, log := range logs {
		// Create a unique key for deduplication
		key := fmt.Sprintf("%s-%d", log.OrderID, len(nodes))
		if seen[key] {
			continue
		}
		seen[key] = true

		node := &models.VersionNode{
			ID:         log.ID,
			OrderID:    log.OrderID,
			Version:    1, // Default version, actual version would need to be calculated
			Timestamp: log.Timestamp,
			ActionType: log.ActionType,
			OperatorID: log.OperatorID,
			PatientID:  log.PatientID,
			DoctorID:   log.DoctorID,
		}
		nodes = append(nodes, node)
	}
	return nodes
}

// buildVersionGraph builds a version graph from operation logs
func buildVersionGraph(logs []*storage.OperationLog) (*models.VersionGraph, error) {
	graph := models.NewVersionGraph()

	// Group logs by order ID and sort by timestamp
	orderLogs := make(map[string][]*storage.OperationLog)
	for _, log := range logs {
		orderLogs[log.OrderID] = append(orderLogs[log.OrderID], log)
	}

	versionCounters := make(map[string]int)

	for orderID, orderOps := range orderLogs {
		// Sort by timestamp
		sortOperations(orderOps)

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
				changeType := classifyChange(orderOps[i-1], op)
				graph.AddEdge(
					fmt.Sprintf("%s-v%d", orderID, prevVersion),
					fmt.Sprintf("%s-v%d", orderID, version),
					models.EdgeType(changeType),
				)
			}
		}
	}

	return graph, nil
}

// sortOperations sorts operations by timestamp
func sortOperations(ops []*storage.OperationLog) {
	for i := 0; i < len(ops)-1; i++ {
		for j := i + 1; j < len(ops); j++ {
			if ops[i].Timestamp > ops[j].Timestamp {
				ops[i], ops[j] = ops[j], ops[i]
			}
		}
	}
}

// classifyChange determines the type of change between two operations
func classifyChange(before, after *storage.OperationLog) string {
	if before == nil || after.BeforeContent.String == "" {
		return "NEW"
	}
	if after.AfterContent.String == "" {
		return "CANCEL"
	}
	if strings.Contains(after.ActionType, "STOP") || strings.Contains(after.ActionType, "CANCEL") {
		return "STOP"
	}
	return "MODIFY"
}

// showGraphView displays the version graph for the query results
func showGraphView(vd *diff.VersionDiff, graph *models.VersionGraph, nodes []*models.VersionNode) error {
	if len(nodes) == 0 {
		fmt.Println("无可显示的版本图")
		return nil
	}

	// Get unique order IDs
	orderIDs := make(map[string]bool)
	for _, node := range nodes {
		orderIDs[node.OrderID] = true
	}

	fmt.Println("=== 医嘱版本图 ===")
	fmt.Println()

	for orderID := range orderIDs {
		output, err := vd.GraphView(graph, orderID)
		if err != nil {
			return err
		}
		fmt.Println(output)
	}
	return nil
}

// paginatedOutput displays results with pagination
func paginatedOutput(nodes []*models.VersionNode, vd *diff.VersionDiff, allNodes []*models.VersionNode, logs []*storage.OperationLog) error {
	total := len(nodes)
	totalPages := (total + pageSize - 1) / pageSize

	if flagPage < 1 {
		flagPage = 1
	}
	if flagPage > totalPages {
		flagPage = totalPages
	}

	start := (flagPage - 1) * pageSize
	end := start + pageSize
	if end > total {
		end = total
	}

	pageNodes := nodes[start:end]

	fmt.Printf("=== 查询结果 (第 %d/%d 页, 共 %d 条) ===\n\n", flagPage, totalPages, total)

	// Create a map for quick lookup of before/after content
	logMap := make(map[string]*storage.OperationLog)
	for _, log := range logs {
		key := log.OrderID + "-" + log.Timestamp
		logMap[key] = log
	}

	for i, node := range pageNodes {
		actualIndex := start + i + 1
		fmt.Printf("[%d] %s | %s | %s | 操作人: %s\n",
			actualIndex,
			node.OrderID,
			node.Timestamp,
			node.ActionType,
			node.OperatorID)
		fmt.Printf("    患者: %s | 医生: %s\n", node.PatientID, node.DoctorID)

		// Show version info
		fmt.Printf("    版本: v%d\n", node.Version)

		// Find corresponding log for before/after content
		key := node.OrderID + "-" + node.Timestamp
		if log, ok := logMap[key]; ok {
			if log.BeforeContent.String != "" || log.AfterContent.String != "" {
				differ := diff.NewDiffer(utils.IsColorEnabled())
				d, err := differ.GenerateDiff(log.BeforeContent.String, log.AfterContent.String, node.OrderID)
				if err == nil {
					fmt.Println("    --- 变更内容 ---")
					fmt.Print(differ.FormatOutput(d))
				}
			}
		}
		fmt.Println()
	}

	// Pagination navigation hint
	if totalPages > 1 {
		fmt.Printf("--- 使用 --page N 查看更多 (例: --page %d) ---\n", flagPage+1)
	}

	return nil
}

// interactiveBrowse provides interactive browsing of results
func interactiveBrowse(nodes []*models.VersionNode, vd *diff.VersionDiff, logs []*storage.OperationLog) error {
	currentPage := 0
	totalPages := (len(nodes) + pageSize - 1) / pageSize

	// Create a map for quick lookup
	logMap := make(map[string]*storage.OperationLog)
	for _, log := range logs {
		key := log.OrderID + "-" + log.Timestamp
		logMap[key] = log
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		start := currentPage * pageSize
		end := start + pageSize
		if end > len(nodes) {
			end = len(nodes)
		}

		pageNodes := nodes[start:end]

		fmt.Println("=== 交互式浏览模式 ===")
		fmt.Printf("第 %d/%d 页，共 %d 条记录\n\n", currentPage+1, totalPages, len(nodes))

		// Display current page
		for i, node := range pageNodes {
			actualIndex := start + i + 1
			fmt.Printf("[%d] %s | %s | %s | 操作人: %s\n",
				actualIndex,
				node.OrderID,
				node.Timestamp,
				node.ActionType,
				node.OperatorID)
		}

		fmt.Println("\n--- 操作提示 ---")
		fmt.Println("n/N: 下一页/上一页")
		fmt.Println("q: 退出")
		fmt.Println("Enter ID (如 1, 2): 查看详情")
		fmt.Println()

		fmt.Print("请输入命令: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch strings.ToLower(input) {
		case "n":
			if currentPage < totalPages-1 {
				currentPage++
			} else {
				fmt.Println("已经是最后一页")
			}
		case "p":
			if currentPage > 0 {
				currentPage--
			} else {
				fmt.Println("已经是第一页")
			}
		case "q", "quit", "exit":
			fmt.Println("退出浏览")
			return nil
		default:
			// Try to parse as index
			if idx, err := strconv.Atoi(input); err == nil {
				idx--
				if idx >= 0 && idx < len(nodes) {
					showDetail(nodes[idx], logMap, vd)
				} else {
					fmt.Println("无效的索引")
				}
			} else {
				fmt.Println("未知命令")
			}
		}
	}
}

// showDetail shows detailed information for a specific node
func showDetail(node *models.VersionNode, logMap map[string]*storage.OperationLog, vd *diff.VersionDiff) {
	fmt.Println()
	fmt.Printf("=== 记录详情 #%s ===\n", node.GetID())
	fmt.Printf("医嘱ID: %s\n", node.OrderID)
	fmt.Printf("版本: v%d\n", node.Version)
	fmt.Printf("时间: %s\n", node.Timestamp)
	fmt.Printf("操作类型: %s\n", node.ActionType)
	fmt.Printf("操作人: %s\n", node.OperatorID)
	fmt.Printf("患者ID: %s\n", node.PatientID)
	fmt.Printf("医生ID: %s\n", node.DoctorID)

	// Show change details if available
	key := node.OrderID + "-" + node.Timestamp
	if log, ok := logMap[key]; ok {
		if log.BeforeContent.String != "" || log.AfterContent.String != "" {
			fmt.Println("\n--- 变更内容 ---")
			differ := diff.NewDiffer(utils.IsColorEnabled())
			d, err := differ.GenerateDiff(log.BeforeContent.String, log.AfterContent.String, node.OrderID)
			if err == nil {
				fmt.Print(differ.FormatOutput(d))
			}
		}
	}
	fmt.Println()
}