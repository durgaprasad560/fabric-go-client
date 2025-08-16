package main

import "time"

type Account struct {
	ID          string  `json:"id"`
	DealerID    string  `json:"dealerId"`
	MSISDN      string  `json:"msisdn"`
	MPIN        string  `json:"mpin"`
	Balance     float64 `json:"balance"`
	Status      string  `json:"status"`
	TransAmount float64 `json:"transAmount"`
	TransType   string  `json:"transType"`
	Remarks     string  `json:"remarks"`
	UpdatedAt   string  `json:"updatedAt"`
}

func NewTimestamp() string {
	return time.Now().UTC().Format(time.RFC3339)
}
