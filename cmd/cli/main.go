// Package main CLI entry point for his-order-tracer
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"his-order-tracer/cmd/cli/commands"
	"his-order-tracer/pkg/utils"
)

var (
	version   = "0.1.0"
	dbPath    string
	logLevel  string
	outputFmt string
	noColor   bool
)

var rootCmd = &cobra.Command{
	Use:   "his-order-tracer",
	Short: "医嘱操作溯源Git-Diff工具",
	Long: `读取HIS操作日志，将医嘱变更建模为版本图，
用类似git diff的文本可视化展示「谁在什么时间因为什么改了谁的哪条医嘱」。
支持按患者/医生/时间范围查询，输出操作链报告。`,
	Version: version,
}

func init() {
	rootCmd.PersistentFlags().StringVar(&dbPath, "db-path", "./data/his-order-tracer.db", "SQLite数据库路径")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "日志级别: debug, info, warn, error")
	rootCmd.PersistentFlags().StringVar(&outputFmt, "output-format", "terminal", "输出格式: terminal, json, text")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "禁用终端颜色输出")

	// Register subcommands
	rootCmd.AddCommand(commands.QueryCmd)
	rootCmd.AddCommand(commands.ImportCmd)
	rootCmd.AddCommand(commands.ExportCmd)
	rootCmd.AddCommand(commands.BrowseCmd)
}

func main() {
	// Force color setting based on --no-color flag
	if noColor {
		utils.ForceNoColor()
	}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}