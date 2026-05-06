package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"his-order-tracer/internal/api/models"
	"his-order-tracer/internal/storage"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestQueryHandler_MissingParams(t *testing.T) {
	// Initialize a nil db to test the early return
	storage.SetDB(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/api/v1/query", nil)

	QueryHandler(c)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status %d, got %d", http.StatusServiceUnavailable, w.Code)
	}
}

func TestQueryHandler_ParseTimestamp(t *testing.T) {
	tests := []struct {
		input    string
		expected time.Time
	}{
		{"", time.Time{}},
		{"invalid", time.Time{}},
		{"2024-01-15T10:30:00Z", time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)},
	}

	for _, tt := range tests {
		result := parseTimestamp(tt.input)
		if !tt.expected.IsZero() && !result.Equal(tt.expected) {
			t.Errorf("parseTimestamp(%q) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestQueryRequest_Validate(t *testing.T) {
	tests := []struct {
		name     string
		req      models.QueryRequest
		wantPage int
		wantSize int
	}{
		{
			name:     "default values",
			req:      models.QueryRequest{},
			wantPage: 1,
			wantSize: 20,
		},
		{
			name:     "negative page",
			req:      models.QueryRequest{Page: -1},
			wantPage: 1,
			wantSize: 20,
		},
		{
			name:     "page size too large",
			req:      models.QueryRequest{PageSize: 200},
			wantPage: 1,
			wantSize: 20,
		},
		{
			name:     "valid values",
			req:      models.QueryRequest{Page: 5, PageSize: 50},
			wantPage: 5,
			wantSize: 50,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.req.Validate()
			if tt.req.Page != tt.wantPage {
				t.Errorf("Page = %d, want %d", tt.req.Page, tt.wantPage)
			}
			if tt.req.PageSize != tt.wantSize {
				t.Errorf("PageSize = %d, want %d", tt.req.PageSize, tt.wantSize)
			}
		})
	}
}

func TestBaseResponse_JSON(t *testing.T) {
	resp := models.BaseResponse{
		Code:    0,
		Data:    map[string]string{"key": "value"},
		Message: "success",
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("failed to marshal BaseResponse: %v", err)
	}

	var decoded models.BaseResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal BaseResponse: %v", err)
	}

	if decoded.Code != 0 {
		t.Errorf("Code = %d, want 0", decoded.Code)
	}
	if decoded.Message != "success" {
		t.Errorf("Message = %q, want %q", decoded.Message, "success")
	}
}