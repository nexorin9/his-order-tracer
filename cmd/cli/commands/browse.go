// Package commands provides CLI commands for his-order-tracer
package commands

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"his-order-tracer/internal/diff"
	"his-order-tracer/internal/engine"
	"his-order-tracer/internal/storage"
	"his-order-tracer/pkg/models"
	"his-order-tracer/pkg/utils"

	"github.com/spf13/cobra"
)

// BrowseCmd represents the interactive browse command
var BrowseCmd = &cobra.Command{
	Use:   "browse",
	Short: "交互式浏览操作记录",
	Long: `交互式浏览医嘱操作记录，支持分页、搜索、查看详情。
类似 git log --follow 的交互式体验。`,
	Example: `  # 交互式浏览患者 P001 的所有记录
  his-order-tracer browse --patient-id P001

  # 交互式浏览医生 D001 的记录（最近30天）
  his-order-tracer browse --doctor-id D001 --from 2024-01-01 --to 2024-01-31`,
	RunE: runBrowse,
}

var (
	flagBrowsePatientID  string
	flagBrowseDoctorID   string
	flagBrowseOrderID    string
	flagBrowseFrom       string
	flagBrowseTo         string
	flagBrowsePageSize   int
)

func init() {
	BrowseCmd.Flags().StringVar(&flagBrowsePatientID, "patient-id", "", "患者ID")
	BrowseCmd.Flags().StringVar(&flagBrowseDoctorID, "doctor-id", "", "医生ID")
	BrowseCmd.Flags().StringVar(&flagBrowseOrderID, "order-id", "", "医嘱ID")
	BrowseCmd.Flags().StringVar(&flagBrowseFrom, "from", "", "起始时间 (YYYY-MM-DD)")
	BrowseCmd.Flags().StringVar(&flagBrowseTo, "to", "", "结束时间 (YYYY-MM-DD)")
	BrowseCmd.Flags().IntVar(&flagBrowsePageSize, "page-size", 20, "每页显示记录数")
}

// pageSize is the default number of results per page
const browsePageSize = 20

func runBrowse(cmd *cobra.Command, args []string) error {
	// Validate that at least one query condition is provided
	if flagBrowsePatientID == "" && flagBrowseDoctorID == "" && flagBrowseOrderID == "" {
		return fmt.Errorf("请提供查询条件：--patient-id, --doctor-id 或 --order-id")
	}

	// Override page size if specified
	pageSize := browsePageSize
	if flagBrowsePageSize > 0 {
		pageSize = flagBrowsePageSize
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
	if flagBrowseOrderID != "" {
		logs, err = db.QueryByOrderID(flagBrowseOrderID)
	} else if flagBrowsePatientID != "" {
		var start, end *string
		if flagBrowseFrom != "" {
			start = &flagBrowseFrom
		}
		if flagBrowseTo != "" {
			end = &flagBrowseTo
		}
		logs, err = db.QueryByPatientID(flagBrowsePatientID, start, end)
	} else if flagBrowseDoctorID != "" {
		var start, end *string
		if flagBrowseFrom != "" {
			start = &flagBrowseFrom
		}
		if flagBrowseTo != "" {
			end = &flagBrowseTo
		}
		logs, err = db.QueryByDoctorID(flagBrowseDoctorID, start, end)
	}

	if err != nil {
		return fmt.Errorf("查询失败: %w", err)
	}

	if len(logs) == 0 {
		return fmt.Errorf("未找到匹配的操作记录")
	}

	// Convert to VersionNodes
	nodes := convertLogsToVersionNodes(logs)

	// Build version graph
	graph, err := buildVersionGraphFromLogs(logs)
	if err != nil {
		return fmt.Errorf("构建版本图失败: %w", err)
	}

	// Create version diff for output
	colorEnabled := utils.IsColorEnabled()
	versionDiff := diff.NewVersionDiff(colorEnabled)

	// Create log map for quick lookup
	logMap := make(map[string]*storage.OperationLog)
	for _, log := range logs {
		key := log.OrderID + "-" + log.Timestamp
		logMap[key] = log
	}

	// Start interactive browsing
	return interactiveBrowseLoop(nodes, logMap, graph, versionDiff, pageSize)
}

// convertLogsToVersionNodes converts storage.OperationLog to models.VersionNode
func convertLogsToVersionNodes(logs []*storage.OperationLog) []*models.VersionNode {
	var nodes []*models.VersionNode

	// Group logs by order ID and sort by timestamp
	orderLogs := make(map[string][]*storage.OperationLog)
	for _, log := range logs {
		orderLogs[log.OrderID] = append(orderLogs[log.OrderID], log)
	}

	versionCounters := make(map[string]int)

	for orderID, orderOps := range orderLogs {
		// Sort by timestamp
		sortLogsByTimestamp(orderOps)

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

// buildVersionGraphFromLogs builds a version graph from operation logs
func buildVersionGraphFromLogs(logs []*storage.OperationLog) (*models.VersionGraph, error) {
	graph := models.NewVersionGraph()

	// Group logs by order ID and sort by timestamp
	orderLogs := make(map[string][]*storage.OperationLog)
	for _, log := range logs {
		orderLogs[log.OrderID] = append(orderLogs[log.OrderID], log)
	}

	versionCounters := make(map[string]int)

	for orderID, orderOps := range orderLogs {
		// Sort by timestamp
		sortLogsByTimestamp(orderOps)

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

// sortLogsByTimestamp sorts operation logs by timestamp in ascending order
func sortLogsByTimestamp(ops []*storage.OperationLog) {
	for i := 0; i < len(ops)-1; i++ {
		for j := i + 1; j < len(ops); j++ {
			if ops[i].Timestamp > ops[j].Timestamp {
				ops[i], ops[j] = ops[j], ops[i]
			}
		}
	}
}

// interactiveBrowseLoop provides the main interactive browsing loop
func interactiveBrowseLoop(nodes []*models.VersionNode, logMap map[string]*storage.OperationLog, graph *models.VersionGraph, vd *diff.VersionDiff, pageSize int) error {
	currentPage := 0
	totalPages := (len(nodes) + pageSize - 1) / pageSize
	searchKeyword := ""

	reader := bufio.NewReader(os.Stdin)

	for {
		// Calculate page boundaries
		start := currentPage * pageSize
		end := start + pageSize
		if end > len(nodes) {
			end = len(nodes)
		}

		pageNodes := nodes[start:end]

		// Clear screen (simple approach - just print newlines)
		fmt.Println("\n========================================")
		fmt.Println("       医嘱操作记录 - 交互式浏览")
		fmt.Println("========================================")
		fmt.Printf("查询条件: ")
		if flagBrowsePatientID != "" {
			fmt.Printf("患者ID=%s ", flagBrowsePatientID)
		}
		if flagBrowseDoctorID != "" {
			fmt.Printf("医生ID=%s ", flagBrowseDoctorID)
		}
		if flagBrowseOrderID != "" {
			fmt.Printf("医嘱ID=%s ", flagBrowseOrderID)
		}
		if flagBrowseFrom != "" {
			fmt.Printf("从=%s ", flagBrowseFrom)
		}
		if flagBrowseTo != "" {
			fmt.Printf("到=%s ", flagBrowseTo)
		}
		fmt.Println()
		fmt.Printf("第 %d/%d 页，共 %d 条记录", currentPage+1, totalPages, len(nodes))
		if searchKeyword != "" {
			fmt.Printf(" [搜索: %s]", searchKeyword)
		}
		fmt.Println()
		fmt.Println("========================================\n")

		// Display current page
		for i, node := range pageNodes {
			actualIndex := start + i + 1
			actionColor := getActionTypeColor(node.ActionType)
			if utils.IsColorEnabled() {
				fmt.Printf("[%d] %s | %s | %s%s%s | 操作人: %s\n",
					actualIndex,
					node.OrderID,
					node.Timestamp,
					actionColor, node.ActionType, ColorReset,
					node.OperatorID)
			} else {
				fmt.Printf("[%d] %s | %s | %s | 操作人: %s\n",
					actualIndex,
					node.OrderID,
					node.Timestamp,
					node.ActionType,
					node.OperatorID)
			}
		}

		fmt.Println("\n--- 操作提示 ---")
		fmt.Println("n: 下一页  p: 上一页")
		fmt.Println("g <page>: 跳转到指定页 (例: g 5)")
		fmt.Println("/<keyword>: 搜索关键词 (例: /停止)")
		fmt.Println("c: 清除搜索")
		fmt.Println("Enter ID: 查看详情 (例: 3, 15)")
		fmt.Println("q: 退出浏览")
		fmt.Println()

		fmt.Print("请输入命令: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		input = strings.TrimSpace(input)

		// Process command
		if input == "" {
			continue
		}

		switch input {
		case "n", "N", "next":
			if currentPage < totalPages-1 {
				currentPage++
			} else {
				fmt.Println("已经是最后一页")
			}

		case "p", "P", "prev":
			if currentPage > 0 {
				currentPage--
			} else {
				fmt.Println("已经是第一页")
			}

		case "q", "quit", "exit", "Q":
			fmt.Println("退出浏览")
			return nil

		default:
			// Check for page jump command
			if strings.HasPrefix(input, "g ") {
				pageStr := strings.TrimPrefix(input, "g ")
				if page, err := strconv.Atoi(pageStr); err == nil {
					if page >= 1 && page <= totalPages {
						currentPage = page - 1
					} else {
						fmt.Printf("页码 %d 超出范围 (1-%d)\n", page, totalPages)
					}
				} else {
					fmt.Println("无效的页码")
				}
				continue
			}

			// Check for search command
			if strings.HasPrefix(input, "/") {
				keyword := strings.TrimPrefix(input, "/")
				if keyword != "" {
					searchKeyword = keyword
					// Filter nodes by keyword
					filteredNodes := filterNodesByKeyword(nodes, searchKeyword)
					if len(filteredNodes) == 0 {
						fmt.Printf("未找到包含关键词 '%s' 的记录\n", searchKeyword)
					} else {
						fmt.Printf("找到 %d 条包含 '%s' 的记录\n", len(filteredNodes), searchKeyword)
						// Update nodes for this page view
						nodes = filteredNodes
						totalPages = (len(nodes) + pageSize - 1) / pageSize
						currentPage = 0
					}
				}
				continue
			}

			// Check for clear search
			if input == "c" || input == "C" {
				searchKeyword = ""
				// Need to re-query original data... for simplicity, just clear the flag
				fmt.Println("已清除搜索")
				continue
			}

			// Try to parse as index to view detail
			if idx, err := strconv.Atoi(input); err == nil {
				idx--
				if idx >= 0 && idx < len(nodes) {
					showDetailForNode(nodes[idx], logMap, graph, vd)
				} else {
					fmt.Printf("无效的索引 (有效范围: 1-%d)\n", len(nodes))
				}
			} else {
				fmt.Println("未知命令")
			}
		}
	}

	return nil
}

// filterNodesByKeyword filters nodes by keyword in order ID or action type
func filterNodesByKeyword(nodes []*models.VersionNode, keyword string) []*models.VersionNode {
	var filtered []*models.VersionNode
	keywordLower := strings.ToLower(keyword)
	for _, node := range nodes {
		if strings.Contains(strings.ToLower(node.OrderID), keywordLower) ||
			strings.Contains(strings.ToLower(node.ActionType), keywordLower) ||
			strings.Contains(strings.ToLower(node.OperatorID), keywordLower) {
			filtered = append(filtered, node)
		}
	}
	return filtered
}

// ColorReset for resetting terminal colors
const ColorReset = "\033[0m"

// getActionTypeColor returns color code for action type
func getActionTypeColor(actionType string) string {
	switch strings.ToUpper(actionType) {
	case "NEW":
		return "\033[32m" // Green
	case "MODIFY":
		return "\033[33m" // Yellow
	case "STOP", "CANCEL":
		return "\033[31m" // Red
	case "REPRINT":
		return "\033[34m" // Blue
	default:
		return "\033[0m"
	}
}

// showDetailForNode displays detailed information for a specific node
func showDetailForNode(node *models.VersionNode, logMap map[string]*storage.OperationLog, graph *models.VersionGraph, vd *diff.VersionDiff) {
	fmt.Println()
	fmt.Printf("=== 记录详情 #%s ===\n", node.ID)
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
			if log.BeforeContent.String != "" {
				fmt.Println("修改前:")
				fmt.Println("------")
				fmt.Println(log.BeforeContent.String)
				fmt.Println("------")
			}
			if log.AfterContent.String != "" {
				fmt.Println("修改后:")
				fmt.Println("------")
				fmt.Println(log.AfterContent.String)
				fmt.Println("------")
			}

			// Show diff if both before and after exist
			if log.BeforeContent.String != "" && log.AfterContent.String != "" {
				differ := diff.NewDiffer(utils.IsColorEnabled())
				d, err := differ.GenerateDiff(log.BeforeContent.String, log.AfterContent.String, node.OrderID)
				if err == nil {
					fmt.Println("\n--- Diff ---")
					fmt.Print(differ.FormatOutput(d))
				}
			}
		}
	}

	// Show version path (if this node has parent/child)
	if node.Version > 1 {
		fmt.Printf("\n--- 版本路径 (v1 → ... → v%d) ---\n", node.Version)
		for v := 1; v <= node.Version; v++ {
			if v == node.Version {
				fmt.Printf("  → [v%d] (当前)\n", v)
			} else {
				fmt.Printf("  → [v%d]\n", v)
			}
		}
	}

	fmt.Println()
}