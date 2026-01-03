package entities

import "github.com/samber/mo"

type ServiceEntry struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type ServiceEntryAttrs struct {
	UserID    string
	ServiceID string
	OrderID   string
	Cost      float64
}

type ServiceEntryFilter struct {
	UserID    mo.Option[string]
	ServiceID mo.Option[string]
	OrderID   mo.Option[string]
}
