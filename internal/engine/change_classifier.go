package engine

import (
	"strings"
)

// ActionType represents the type of order change
type ActionType string

const (
	ActionNew    ActionType = "NEW"
	ActionModify ActionType = "MODIFY"
	ActionStop   ActionType = "STOP"
	ActionCancel ActionType = "CANCEL"
	ActionReprint ActionType = "REPRINT"
)

// ChangeClassifier classifies order changes from before/after content
type ChangeClassifier struct{}

func NewChangeClassifier() *ChangeClassifier {
	return &ChangeClassifier{}
}

// ClassifyChange determines the action type from before and after content
func (c *ChangeClassifier) ClassifyChange(before, after string) ActionType {
	// New order: no before content
	if before == "" && after != "" {
		return ActionNew
	}

	// Cancel order: no after content
	if before != "" && after == "" {
		return ActionCancel
	}

	// Both empty: invalid
	if before == "" && after == "" {
		return ActionModify // default
	}

	// Check for stop action
	if containsStopKeywords(before) || containsStopKeywords(after) {
		return ActionStop
	}

	// Check for reprint
	if strings.Contains(before, "重打") || strings.Contains(after, "重打") {
		return ActionReprint
	}

	// Default to modify
	return ActionModify
}

func containsStopKeywords(content string) bool {
	stopKeywords := []string{"停止", "停用", "取消", "作废", "STOP", "CANCEL"}
	content = strings.ToLower(content)
	for _, kw := range stopKeywords {
		if strings.Contains(content, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}