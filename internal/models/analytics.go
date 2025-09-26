package models


type SummaryStats struct {
    TotalEvents     int     `json:"total_events"`
    AvgResponseTime float64 `json:"avg_response_time"`
    TopPage         string  `json:"top_page"`
}
