package models

// Types
type User struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Address string  `json:"address"`
	Age     int     `json:"age"`
	Height  float32 `json:"height"`
}

// create nullable fields
type UserPatch struct {
	Name    *string  `json:"name"`
	Address *string  `json:"address"`
	Age     *int     `json:"age"`
	Height  *float32 `json:"height"`
}
