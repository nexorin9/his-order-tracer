package models

// EdgeType represents the type of change between versions
type EdgeType string

const (
	EdgeChange EdgeType = "CHANGE"
	EdgeFork   EdgeType = "FORK"
)

// Edge represents a relationship between two version nodes
type Edge struct {
	FromVersion string   `json:"from_version"`
	ToVersion   string   `json:"to_version"`
	ChangeType  EdgeType `json:"change_type"`
}