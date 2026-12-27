package models

// DashboardStats is the summary shown on the dashboard cards.
type DashboardStats struct {
	TotalServices   int     `json:"total_services"`
	UpServices      int     `json:"up_services"`
	DownServices    int     `json:"down_services"`
	UnknownServices int     `json:"unknown_services"`
	OpenIncidents   int     `json:"open_incidents"`
	AvgResponseMs   float64 `json:"avg_response_ms"`
}
