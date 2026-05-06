// Package handlers API request handlers
package handlers

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"his-order-tracer/internal/api/models"
	"his-order-tracer/internal/engine"
	"his-order-tracer/internal/storage"

	"github.com/gin-gonic/gin"
)

// QueryHandler 处理查询请求
func QueryHandler(c *gin.Context) {
	var req models.QueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.BaseResponse{
			Code:    400,
			Message: "invalid parameter: " + err.Error(),
		})
		return
	}

	req.Validate()

	db := storage.GetDB()
	if db == nil {
		c.JSON(http.StatusServiceUnavailable, models.BaseResponse{
			Code:    503,
			Message: "database not initialized",
		})
		return
	}

	var logs []*storage.OperationLog
	var err error

	// 根据请求参数选择查询路径
	if req.OrderID != "" {
		logs, err = db.QueryByOrderID(req.OrderID)
	} else if req.PatientID != "" {
		var startTime, endTime *string
		if req.From != nil {
			s := req.From.Format(time.RFC3339)
			startTime = &s
		}
		if req.To != nil {
			e := req.To.Format(time.RFC3339)
			endTime = &e
		}
		logs, err = db.QueryByPatientID(req.PatientID, startTime, endTime)
	} else if req.DoctorID != "" {
		var startTime, endTime *string
		if req.From != nil {
			s := req.From.Format(time.RFC3339)
			startTime = &s
		}
		if req.To != nil {
			e := req.To.Format(time.RFC3339)
			endTime = &e
		}
		logs, err = db.QueryByDoctorID(req.DoctorID, startTime, endTime)
	} else if req.From != nil && req.To != nil {
		logs, err = db.QueryByTimeRange(req.From.Format(time.RFC3339), req.To.Format(time.RFC3339))
	} else {
		c.JSON(http.StatusBadRequest, models.BaseResponse{
			Code:    400,
			Message: "at least one query parameter is required: order_id, patient_id, doctor_id, or time range",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.BaseResponse{
			Code:    500,
			Message: "query failed: " + err.Error(),
		})
		return
	}

	// 转换为DTO
	items := make([]*models.OperationLogDTO, 0, len(logs))
	for _, log := range logs {
		dto := &models.OperationLogDTO{
			ID:         log.ID,
			PatientID:  log.PatientID,
			DoctorID:   log.DoctorID,
			OrderID:    log.OrderID,
			ActionType: log.ActionType,
			Timestamp:  parseTimestamp(log.Timestamp),
			OperatorID: log.OperatorID,
		}
		if log.BeforeContent.Valid {
			dto.BeforeContent = log.BeforeContent.String
		}
		if log.AfterContent.Valid {
			dto.AfterContent = log.AfterContent.String
		}
		if log.StationIP.Valid {
			dto.StationIP = log.StationIP.String
		}
		items = append(items, dto)
	}

	// 分页处理
	total := int64(len(items))
	start := (req.Page - 1) * req.PageSize
	end := start + req.PageSize
	if start > len(items) {
		items = []*models.OperationLogDTO{}
	} else if end > len(items) {
		items = items[start:]
	} else {
		items = items[start:end]
	}

	c.JSON(http.StatusOK, models.BaseResponse{
		Code: 0,
		Data: models.QueryResponse{
			Items:    items,
			Total:    total,
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Message: "success",
	})
}

// parseTimestamp parses RFC3339 timestamp string to time.Time
func parseTimestamp(ts string) time.Time {
	if ts == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return time.Time{}
	}
	return t
}

// OrderDiffHandler 处理医嘱版本对比请求
func OrderDiffHandler(c *gin.Context) {
	orderID := c.Param("order_id")
	if orderID == "" {
		c.JSON(http.StatusBadRequest, models.BaseResponse{
			Code:    400,
			Message: "order_id is required",
		})
		return
	}

	fromVersion := c.DefaultQuery("from_version", "")
	toVersion := c.DefaultQuery("to_version", "")

	db := storage.GetDB()
	if db == nil {
		c.JSON(http.StatusServiceUnavailable, models.BaseResponse{
			Code:    503,
			Message: "database not initialized",
		})
		return
	}

	// 查询该医嘱的所有操作记录
	logs, err := db.QueryByOrderID(orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.BaseResponse{
			Code:    500,
			Message: "query failed: " + err.Error(),
		})
		return
	}

	if len(logs) == 0 {
		c.JSON(http.StatusNotFound, models.BaseResponse{
			Code:    404,
			Message: "order not found: " + orderID,
		})
		return
	}

	// 转换为 VersionNode 列表
	nodes := make([]*models.VersionNode, 0, len(logs))
	for i, log := range logs {
		node := &models.VersionNode{
			ID:         log.ID,
			OrderID:    log.OrderID,
			Version:    i + 1,
			Timestamp:  log.Timestamp,
			ActionType: log.ActionType,
			OperatorID: log.OperatorID,
			PatientID:  log.PatientID,
			DoctorID:   log.DoctorID,
		}
		nodes = append(nodes, node)
	}

	// 构建版本图
	graph := models.NewVersionGraph()
	for _, node := range nodes {
		graph.AddNode(node)
	}
	// 添加边（按版本顺序）
	for i := 0; i < len(nodes)-1; i++ {
		graph.AddEdge(nodes[i].GetID(), nodes[i+1].GetID(), models.EdgeType("modified"))
	}

	// 生成 Diff
	vd := NewVersionDiff(false) // API 默认不带颜色
	var diffOutput string

	if fromVersion != "" && toVersion != "" {
		// 比较指定版本
		fromIdx := stringToInt(fromVersion) - 1
		toIdx := stringToInt(toVersion) - 1
		if fromIdx >= 0 && fromIdx < len(nodes) && toIdx >= 0 && toIdx < len(nodes) {
			diffOutput, _ = vd.CompareTwoVersions(nodes[fromIdx], nodes[toIdx])
		}
	} else if len(nodes) >= 2 {
		// 比较最后两个版本
		diffOutput, _ = vd.CompareTwoVersions(nodes[len(nodes)-2], nodes[len(nodes)-1])
	}

	// 转换为 DTO
	versions := make([]*models.OrderVersionDTO, 0, len(nodes))
	for _, node := range nodes {
		versions = append(versions, &models.OrderVersionDTO{
			Version:    node.Version,
			ActionType: node.ActionType,
			CreatedAt:  parseTimestamp(node.Timestamp),
			CreatedBy:  node.OperatorID,
		})
	}

	c.JSON(http.StatusOK, models.BaseResponse{
		Code: 0,
		Data: models.DiffResponse{
			OrderID:  orderID,
			Versions: versions,
			Diff:     diffOutput,
		},
		Message: "success",
	})
}

// stringToInt converts string to int, returns 0 on error
func stringToInt(s string) int {
	if s == "" {
		return 0
	}
	var result int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		result = result*10 + int(c-'0')
	}
	return result
}

// ExportHandler 处理导出请求
func ExportHandler(c *gin.Context) {
	format := c.DefaultQuery("format", "json")
	if format == "" {
		format = "json"
	}

	db := storage.GetDB()
	if db == nil {
		c.JSON(http.StatusServiceUnavailable, models.BaseResponse{
			Code:    503,
			Message: "database not initialized",
		})
		return
	}

	// 解析查询参数
	patientID := c.Query("patient_id")
	doctorID := c.Query("doctor_id")
	orderID := c.Query("order_id")
	from := c.Query("from")
	to := c.Query("to")

	var logs []*storage.OperationLog
	var err error

	// 根据参数选择查询路径
	if orderID != "" {
		logs, err = db.QueryByOrderID(orderID)
	} else if patientID != "" {
		logs, err = db.QueryByPatientID(patientID, ptrString(from), ptrString(to))
	} else if doctorID != "" {
		logs, err = db.QueryByDoctorID(doctorID, ptrString(from), ptrString(to))
	} else if from != "" && to != "" {
		logs, err = db.QueryByTimeRange(from, to)
	} else {
		c.JSON(http.StatusBadRequest, models.BaseResponse{
			Code:    400,
			Message: "at least one query parameter is required",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, models.BaseResponse{
			Code:    500,
			Message: "query failed: " + err.Error(),
		})
		return
	}

	// 根据 format 生成导出内容
	var content string
	var fileName string

	switch format {
	case "csv":
		content = exportToCSV(logs)
		fileName = "export_" + time.Now().Format("20060102_150405") + ".csv"
	case "markdown", "md":
		content = exportToMarkdown(logs)
		fileName = "export_" + time.Now().Format("20060102_150405") + ".md"
	case "text", "txt":
		content = exportToText(logs)
		fileName = "export_" + time.Now().Format("20060102_150405") + ".txt"
	default: // json
		content = exportToJSON(logs)
		fileName = "export_" + time.Now().Format("20060102_150405") + ".json"
	}

	c.JSON(http.StatusOK, models.BaseResponse{
		Code: 0,
		Data: models.ExportResponse{
			Format:   format,
			Content:  content,
			FileName: fileName,
		},
		Message: "success",
	})
}

// ptrString converts string to pointer
func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// exportToJSON exports logs as JSON
func exportToJSON(logs []*storage.OperationLog) string {
	if len(logs) == 0 {
		return "[]"
	}
	var sb strings.Builder
	sb.WriteString("[\n")
	for i, log := range logs {
		sb.WriteString("  {\n")
		sb.WriteString(fmt.Sprintf("    \"id\": %q,\n", log.ID))
		sb.WriteString(fmt.Sprintf("    \"patient_id\": %q,\n", log.PatientID))
		sb.WriteString(fmt.Sprintf("    \"doctor_id\": %q,\n", log.DoctorID))
		sb.WriteString(fmt.Sprintf("    \"order_id\": %q,\n", log.OrderID))
		sb.WriteString(fmt.Sprintf("    \"action_type\": %q,\n", log.ActionType))
		if log.BeforeContent.Valid {
			sb.WriteString(fmt.Sprintf("    \"before_content\": %q,\n", log.BeforeContent.String))
		}
		if log.AfterContent.Valid {
			sb.WriteString(fmt.Sprintf("    \"after_content\": %q,\n", log.AfterContent.String))
		}
		sb.WriteString(fmt.Sprintf("    \"timestamp\": %q,\n", log.Timestamp))
		sb.WriteString(fmt.Sprintf("    \"operator_id\": %q\n", log.OperatorID))
		sb.WriteString("  }")
		if i < len(logs)-1 {
			sb.WriteString(",\n")
		} else {
			sb.WriteString("\n")
		}
	}
	sb.WriteString("]")
	return sb.String()
}

// exportToCSV exports logs as CSV
func exportToCSV(logs []*storage.OperationLog) string {
	if len(logs) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("ID,PatientID,DoctorID,OrderID,ActionType,BeforeContent,AfterContent,Timestamp,OperatorID,StationIP\n")
	for _, log := range logs {
		sb.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,", log.ID, log.PatientID, log.DoctorID, log.OrderID, log.ActionType))
		if log.BeforeContent.Valid {
			sb.WriteString(fmt.Sprintf("%q,", log.BeforeContent.String))
		} else {
			sb.WriteString(",")
		}
		if log.AfterContent.Valid {
			sb.WriteString(fmt.Sprintf("%q,", log.AfterContent.String))
		} else {
			sb.WriteString(",")
		}
		sb.WriteString(fmt.Sprintf("%s,%s,", log.Timestamp, log.OperatorID))
		if log.StationIP.Valid {
			sb.WriteString(fmt.Sprintf("%s\n", log.StationIP.String))
		} else {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// exportToText exports logs as plain text
func exportToText(logs []*storage.OperationLog) string {
	if len(logs) == 0 {
		return "No records found."
	}
	var sb strings.Builder
	sb.WriteString("医嘱操作记录导出\n")
	sb.WriteString(strings.Repeat("=", 80) + "\n\n")
	for i, log := range logs {
		sb.WriteString(fmt.Sprintf("[%d] %s\n", i+1, log.OrderID))
		sb.WriteString(fmt.Sprintf("  患者: %s | 医生: %s | 操作人: %s\n", log.PatientID, log.DoctorID, log.OperatorID))
		sb.WriteString(fmt.Sprintf("  类型: %s | 时间: %s\n", log.ActionType, log.Timestamp))
		if log.BeforeContent.Valid && log.BeforeContent.String != "" {
			sb.WriteString(fmt.Sprintf("  变更前: %s\n", log.BeforeContent.String))
		}
		if log.AfterContent.Valid && log.AfterContent.String != "" {
			sb.WriteString(fmt.Sprintf("  变更后: %s\n", log.AfterContent.String))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// exportToMarkdown exports logs as Markdown table
func exportToMarkdown(logs []*storage.OperationLog) string {
	if len(logs) == 0 {
		return "No records found."
	}
	var sb strings.Builder
	sb.WriteString("# 医嘱操作记录导出\n\n")
	sb.WriteString(fmt.Sprintf("> 导出时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString("| ID | 患者 | 医生 | 医嘱ID | 操作类型 | 时间 | 操作人 |\n")
	sb.WriteString("|---|---|---|---|---|---|---|\n")
	for _, log := range logs {
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s |\n",
			log.ID, log.PatientID, log.DoctorID, log.OrderID, log.ActionType, log.Timestamp, log.OperatorID))
	}
	return sb.String()
}

// HealthHandler 处理健康检查请求
func HealthHandler(c *gin.Context) {
	// 检查数据库连接状态
	dbStatus := "connected"
	httpStatus := http.StatusOK

	db := storage.GetDB()
	if db == nil {
		dbStatus = "disconnected"
		httpStatus = http.StatusServiceUnavailable
	} else {
		// 执行简单的数据库查询验证连接
		_, err := db.QueryByOrderID("_health_check_")
		if err != nil {
			dbStatus = "error: " + err.Error()
			httpStatus = http.StatusServiceUnavailable
		}
	}

	// 检查磁盘空间 (只检查 db 所在的盘, 使用临时目录)
	diskStatus := "ok"
	// 简单的磁盘空间检查: 尝试创建临时文件
	tempDir := os.TempDir()
	tmpFile := tempDir + "/health_check_tmp"
	if err := os.WriteFile(tmpFile, []byte("check"), 0644); err != nil {
		diskStatus = "warning: cannot write temp file"
	} else {
		os.Remove(tmpFile)
	}

	// 如果数据库有问题, 整体返回 5xx
	if httpStatus != http.StatusOK {
		c.JSON(httpStatus, models.HealthResponse{
			Status:    "degraded",
			Version:   "0.1.0",
			DBStatus:  dbStatus,
			DiskStatus: diskStatus,
		})
		return
	}

	c.JSON(http.StatusOK, models.HealthResponse{
		Status:    "ok",
		Version:   "0.1.0",
		DBStatus:  dbStatus,
		DiskStatus: diskStatus,
	})
}
