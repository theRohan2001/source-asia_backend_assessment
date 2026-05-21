package models

type UserStats struct {
	AcceptedCurrentWindow int `json:"accepted_current_window"`
	RejectedTotal         int `json:"rejected_total"`
}

type StatsResponse struct {
	Users map[string]UserStats `json:"users"`
}