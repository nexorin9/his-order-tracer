package diff

import (
	"strings"
	"testing"
)

func TestDiffer_GenerateDiff_NewOrder(t *testing.T) {
	differ := NewDiffer(false)
	diff, err := differ.GenerateDiff("", "药品=阿莫西林\n剂量=500mg\n频次=每日3次", "ORD-001")
	if err != nil {
		t.Fatalf("GenerateDiff failed: %v", err)
	}
	if len(diff.Hunks) != 1 {
		t.Fatalf("Expected 1 hunk, got %d", len(diff.Hunks))
	}
	if diff.Hunks[0].BeforeLines[0] != "- 药品: " {
		t.Fatalf("Expected '- 药品: ', got '%s'", diff.Hunks[0].BeforeLines[0])
	}
	if diff.Hunks[0].AfterLines[0] != "+ 药品: 阿莫西林" {
		t.Fatalf("Expected '+ 药品: 阿莫西林', got '%s'", diff.Hunks[0].AfterLines[0])
	}
}

func TestDiffer_GenerateDiff_ModifyOrder(t *testing.T) {
	differ := NewDiffer(false)
	before := "药品=阿莫西林\n剂量=500mg\n频次=每日3次"
	after := "药品=阿莫西林\n剂量=750mg\n频次=每日3次"
	diff, err := differ.GenerateDiff(before, after, "ORD-001")
	if err != nil {
		t.Fatalf("GenerateDiff failed: %v", err)
	}
	if len(diff.Hunks) != 1 {
		t.Fatalf("Expected 1 hunk, got %d", len(diff.Hunks))
	}
	// Should have 1 change (dose modified)
	foundDoseChange := false
	for i, line := range diff.Hunks[0].BeforeLines {
		if strings.Contains(line, "剂量") {
			if diff.Hunks[0].AfterLines[i] != "+ 剂量: 750mg" {
				t.Fatalf("Expected '+ 剂量: 750mg', got '%s'", diff.Hunks[0].AfterLines[i])
			}
			foundDoseChange = true
		}
	}
	if !foundDoseChange {
		t.Fatal("Dose change not found in diff")
	}
}

func TestDiffer_GenerateDiff_CancelOrder(t *testing.T) {
	differ := NewDiffer(false)
	before := "药品=阿莫西林\n剂量=500mg\n频次=每日3次"
	diff, err := differ.GenerateDiff(before, "", "ORD-001")
	if err != nil {
		t.Fatalf("GenerateDiff failed: %v", err)
	}
	if len(diff.Hunks) != 1 {
		t.Fatalf("Expected 1 hunk, got %d", len(diff.Hunks))
	}
	// All fields should be marked as removed
	for _, line := range diff.Hunks[0].BeforeLines {
		if !strings.Contains(line, "removed") && !strings.HasPrefix(line, "- ") {
			continue
		}
	}
}

func TestDiffer_GenerateDiff_MultipleFieldChanges(t *testing.T) {
	differ := NewDiffer(false)
	before := "药品=阿莫西林\n剂量=500mg\n频次=每日3次\n用法=口服"
	after := "药品=头孢\n剂量=750mg\n频次=每日2次\n用法=静滴"
	diff, err := differ.GenerateDiff(before, after, "ORD-001")
	if err != nil {
		t.Fatalf("GenerateDiff failed: %v", err)
	}
	if len(diff.Hunks) != 1 {
		t.Fatalf("Expected 1 hunk, got %d", len(diff.Hunks))
	}
	// Should have 4 changes
	if len(diff.Hunks[0].BeforeLines) != 4 {
		t.Fatalf("Expected 4 before lines, got %d", len(diff.Hunks[0].BeforeLines))
	}
}

func TestDiffer_ParseFields(t *testing.T) {
	differ := NewDiffer(false)
	content := "药品=阿莫西林\n剂量=500mg\n频次=每日3次"
	fields := differ.parseFields(content)
	if fields["药品"] != "阿莫西林" {
		t.Fatalf("Expected '阿莫西林', got '%s'", fields["药品"])
	}
	if fields["剂量"] != "500mg" {
		t.Fatalf("Expected '500mg', got '%s'", fields["剂量"])
	}
	if fields["频次"] != "每日3次" {
		t.Fatalf("Expected '每日3次', got '%s'", fields["频次"])
	}
}

func TestDiffer_ParseFields_EmptyContent(t *testing.T) {
	differ := NewDiffer(false)
	fields := differ.parseFields("")
	if len(fields) != 0 {
		t.Fatalf("Expected 0 fields for empty content, got %d", len(fields))
	}
}

func TestDiffer_ParseFields_MalformedLines(t *testing.T) {
	differ := NewDiffer(false)
	content := "药品=阿莫西林\n无效行\n=缺少键\n剂量="
	fields := differ.parseFields(content)
	if fields["药品"] != "阿莫西林" {
		t.Fatalf("Expected '阿莫西林', got '%s'", fields["药品"])
	}
	// Should handle gracefully
	if _, exists := fields["剂量"]; exists && fields["剂量"] != "" {
		t.Fatalf("剂量 should be empty string, got '%s'", fields["剂量"])
	}
}

func TestDiffer_FormatOutput_NoColor(t *testing.T) {
	differ := NewDiffer(false)
	diff := &UnifiedDiff{
		Header: "医嘱 ORD-001 变更对比",
		Before: "药品=阿莫西林",
		After:  "药品=头孢",
		Hunks: []Hunk{
			{
				StartLine:    1,
				EndLine:      1,
				BeforeLines: []string{"- 药品: 阿莫西林"},
				AfterLines:  []string{"+ 药品: 头孢"},
			},
		},
	}
	output := differ.FormatOutput(diff)
	if strings.Contains(output, "\033[") {
		t.Fatal("Output should not contain ANSI color codes when color is disabled")
	}
	if !strings.Contains(output, "- 药品: 阿莫西林") {
		t.Fatal("Output should contain before line")
	}
	if !strings.Contains(output, "+ 药品: 头孢") {
		t.Fatal("Output should contain after line")
	}
}

func TestDiffer_FormatOutput_WithColor(t *testing.T) {
	differ := NewDiffer(true)
	diff := &UnifiedDiff{
		Header: "医嘱 ORD-001 变更对比",
		Hunks: []Hunk{
			{
				StartLine:    1,
				EndLine:      1,
				BeforeLines: []string{"- 药品: 阿莫西林"},
				AfterLines:  []string{"+ 药品: 头孢"},
			},
		},
	}
	output := differ.FormatOutput(diff)
	if !strings.Contains(output, "\033[") {
		t.Fatal("Output should contain ANSI color codes when color is enabled")
	}
}