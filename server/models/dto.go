package models

type TransactionSummaryResp struct {
	TotalIncome float64 `json:"total_income"`
	TotalOutcome float64 `json:"total_outcome"`
	Balance float64 `json:"balance"`
}