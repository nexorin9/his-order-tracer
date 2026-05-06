package adapter

import (
	"fmt"
)

// ParserFactory creates parsers based on vendor type
type ParserFactory struct {
	parsers map[string]func() Parser
}

var defaultFactory *ParserFactory

func init() {
	defaultFactory = &ParserFactory{
		parsers: make(map[string]func() Parser),
	}
	// Register default parsers
	defaultFactory.Register("neusoft", NewNeusoftParser)
	defaultFactory.Register("wing", NewWingParser)
}

// Register registers a parser for a vendor type
func (f *ParserFactory) Register(vendor string, fn func() Parser) {
	f.parsers[vendor] = fn
}

// NewParser creates a parser for the specified vendor
func NewParser(vendor string) (Parser, error) {
	fn, ok := defaultFactory.parsers[vendor]
	if !ok {
		return nil, fmt.Errorf("未知的HIS厂商: %s", vendor)
	}
	return fn(), nil
}

// ListSupportedVendors returns list of registered vendor names
func ListSupportedVendors() []string {
	vendors := make([]string, 0, len(defaultFactory.parsers))
	for v := range defaultFactory.parsers {
		vendors = append(vendors, v)
	}
	return vendors
}
