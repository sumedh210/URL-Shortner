package models

import "time"

type URL struct {
	ID           int64      
    ShortCode    string     
    OriginalURL  string     
    CreatedAt    time.Time  
    ExpiresAt    *time.Time 
    IsActive     bool       
}

// type ShortenRequest struct{
// 	URL 	   string     `json:"url"`
// 	CustomAlias string     `json:"custom_alias,omitempty"`
// }

// type ShortenResponse struct{
// 	ShortCode   string    `json:"short_code"`
// 	OriginalURL string    `json:"original_url"`
// 	CreatedAt   time.Time `json:"created_at"`
// 	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
// }

// type StatsResponse struct {
//     ShortCode   string    `json:"short_code"`
//     OriginalURL string    `json:"original_url"`
//     ClickCount  int64     `json:"click_count"`
//     CreatedAt   time.Time `json:"created_at"`
// }