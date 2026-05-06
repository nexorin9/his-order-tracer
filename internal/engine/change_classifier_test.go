package engine

import (
	"testing"
)

func TestClassifyChange_NewOrder(t *testing.T) {
	classifier := NewChangeClassifier()

	tests := []struct {
		name   string
		before string
		after  string
		want   ActionType
	}{
		{
			name:   "empty before, non-empty after = NEW",
			before: "",
			after:  "医嘱内容：阿司匹林 100mg qd",
			want:   ActionNew,
		},
		{
			name:   "nil before (empty string), non-empty after = NEW",
			before: "",
			after:  "{\"order\":\"布洛芬\",\"dose\":\"200mg\"}",
			want:   ActionNew,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifier.ClassifyChange(tt.before, tt.after)
			if got != tt.want {
				t.Errorf("ClassifyChange(%q, %q) = %q, want %q", tt.before, tt.after, got, tt.want)
			}
		})
	}
}

func TestClassifyChange_CancelOrder(t *testing.T) {
	classifier := NewChangeClassifier()

	tests := []struct {
		name   string
		before string
		after  string
		want   ActionType
	}{
		{
			name:   "non-empty before, empty after = CANCEL",
			before: "医嘱内容：阿司匹林 100mg qd",
			after:  "",
			want:   ActionCancel,
		},
		{
			name:   "non-empty before, whitespace after = CANCEL",
			before: "{\"order\":\"布洛芬\",\"dose\":\"200mg\"}",
			after:  "   ",
			want:   ActionCancel,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifier.ClassifyChange(tt.before, tt.after)
			if got != tt.want {
				t.Errorf("ClassifyChange(%q, %q) = %q, want %q", tt.before, tt.after, got, tt.want)
			}
		})
	}
}

func TestClassifyChange_StopOrder(t *testing.T) {
	classifier := NewChangeClassifier()

	stopKeywords := []string{
		"停止",
		"停用",
		"取消",
		"作废",
		"STOP",
		"CANCEL",
	}

	for _, kw := range stopKeywords {
		t.Run("stop_keyword_"+kw, func(t *testing.T) {
			before := "医嘱内容：阿司匹林 100mg qd"
			after := "状态：" + kw
			got := classifier.ClassifyChange(before, after)
			if got != ActionStop {
				t.Errorf("ClassifyChange with keyword %q = %q, want %q", kw, got, ActionStop)
			}
		})
	}

	// Test with STOP in uppercase
	t.Run("stop_uppercase", func(t *testing.T) {
		got := classifier.ClassifyChange("before", "STOP ORDER")
		if got != ActionStop {
			t.Errorf("ClassifyChange(STOP) = %q, want %q", got, ActionStop)
		}
	})
}

func TestClassifyChange_ReprintOrder(t *testing.T) {
	classifier := NewChangeClassifier()

	tests := []struct {
		name   string
		before string
		after  string
		want   ActionType
	}{
		{
			name:   "重打 in before",
			before: "重打医嘱",
			after:  "医嘱内容：阿司匹林",
			want:   ActionReprint,
		},
		{
			name:   "重打 in after",
			before: "医嘱内容：阿司匹林",
			after:  "重打",
			want:   ActionReprint,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifier.ClassifyChange(tt.before, tt.after)
			if got != tt.want {
				t.Errorf("ClassifyChange(%q, %q) = %q, want %q", tt.before, tt.after, got, tt.want)
			}
		})
	}
}

func TestClassifyChange_ModifyOrder(t *testing.T) {
	classifier := NewChangeClassifier()

	tests := []struct {
		name   string
		before string
		after  string
		want   ActionType
	}{
		{
			name:   "dose changed",
			before: "剂量：100mg",
			after:  "剂量：200mg",
			want:   ActionModify,
		},
		{
			name:   "frequency changed",
			before: "频次：qd",
			after:  "频次：bid",
			want:   ActionModify,
		},
		{
			name:   "both non-empty with changes",
			before: "阿司匹林 100mg qd",
			after:  "阿司匹林 100mg bid",
			want:   ActionModify,
		},
		{
			name:   "both empty defaults to MODIFY",
			before: "",
			after:  "",
			want:   ActionModify,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifier.ClassifyChange(tt.before, tt.after)
			if got != tt.want {
				t.Errorf("ClassifyChange(%q, %q) = %q, want %q", tt.before, tt.after, got, tt.want)
			}
		})
	}
}

func TestContainsStopKeywords(t *testing.T) {
	tests := []struct {
		content string
		want    bool
	}{
		{"停止", true},
		{"停用", true},
		{"取消", true},
		{"作废", true},
		{"STOP", true},
		{"CANCEL", true},
		{"停止医嘱", true},
		{"正常", false},
		{"", false},
		{"阿司匹林", false},
	}

	for _, tt := range tests {
		t.Run(tt.content, func(t *testing.T) {
			got := containsStopKeywords(tt.content)
			if got != tt.want {
				t.Errorf("containsStopKeywords(%q) = %v, want %v", tt.content, got, tt.want)
			}
		})
	}
}
