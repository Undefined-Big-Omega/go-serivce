package models

type MonthlyAnalytics struct {
	Month        string  `json:"month"`
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	NetBalance   float64 `json:"net_balance"`
}

type CreditAnalytics struct {
	TotalCredits    int     `json:"total_credits"`
	TotalDebt       float64 `json:"total_debt"`
	MonthlyPayments float64 `json:"monthly_payments"`
	DebtToIncome    float64 `json:"debt_to_income_ratio"`
}

type BalanceForecast struct {
	Days     int              `json:"days"`
	Forecast []ForecastEntry  `json:"forecast"`
}

type ForecastEntry struct {
	Date    string  `json:"date"`
	Balance float64 `json:"balance"`
}
