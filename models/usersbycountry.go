package models

import "time"

type Item struct {
	ID        string    `json:"_id"`
	CreatedAt time.Time `json:"createdAt"`
}

type UsersByCountryResponse struct {
	Result struct {
		Data struct {
			Items      []Item  `json:"items"`
			NextCursor *string `json:"nextCursor,omitempty"`
		} `json:"data"`
	} `json:"result"`
}
