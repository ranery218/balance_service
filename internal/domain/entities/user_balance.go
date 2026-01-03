package entities

type UserBalance struct {
	UserID  string
	Balance float64
}

type UserChangeAttrs struct {
	UserID string
	Value  float64
}

type UserChangeFilter struct {
	UserID string
}
