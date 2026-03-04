package api

import "time"

type CreateSpendRequest struct {
	HabitId  string  `json:"habit_id"`
	Amount   float64 `json:"amount"`
	Currenct string  `json:"currency"`
}

type SpendResponse struct {
	ID        string    `json:"id"`
	HabitId   string    `json:"habit_id"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	OccuredAt time.Time `json:"occured_at"`
	CreatedAt time.Time `json:"created_at"`
}
