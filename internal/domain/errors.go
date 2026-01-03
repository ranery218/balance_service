package domain

import "errors"

var (
	ErrUserBalanceAlreadyExists  = errors.New("user balance already exists")
	ErrServiceEntryAlreadyExists = errors.New("service entry already exists")
	ErrReportEntryAlreadyExists  = errors.New("report entry already exists")
	ErrUserBalanceNotFound       = errors.New("user balance not found")
	ErrServiceEntryNotFound      = errors.New("service entry not found")
	ErrReportEntriesNotFound       = errors.New("report entry not found")
	ErrInvalidValue              = errors.New("invalid value")
	ErrInvalidCost               = errors.New("invalid cost")
	ErrInvalidRequest            = errors.New("invalid request")
	ErrNotEnoughBalance          = errors.New("not enough balance")
)
