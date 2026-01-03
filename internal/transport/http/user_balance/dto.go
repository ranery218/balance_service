package userbalancehttp

type AddingRequest struct {
	UserID string  `json:"user_id"`
	Value  float64 `json:"value"`
}

type UserBalance struct {
	UserID  string  `json:"user_id"`
	Balance float64 `json:"balance"`
}
