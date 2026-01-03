package entities

import "github.com/samber/mo"

type ReportEntry struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type ReportEntryAttrs struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type ReportEntryFilter struct {
	UserID    mo.Option[string]
	ServiceID mo.Option[string]
	OrderID   mo.Option[string]
}
