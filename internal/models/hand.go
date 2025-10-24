package models

import (
	"time"
)

// Hand model - represents a training hand with full game context
type Hand struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    string    `json:"user_id"` // if using user auth
	Cards     string    `json:"cards"`   // Store as comma-separated string (e.g., "As,Kd,7h,7s")

	// Game scenario fields
	Position        string  `json:"position"`           // e.g., "BTN", "SB", "BB", "UTG", "MP", "CO"
	NumPlayers      int     `json:"num_players"`        // Total players at table (5-9)
	ScenarioDesc    string  `json:"scenario_desc"`      // e.g., "3-bet from UTG, 2 callers"
	PotSize         float64 `json:"pot_size"`           // Pot size in BB
	ToCall          float64 `json:"to_call"`            // Amount to call in BB
	StackSize       float64 `json:"stack_size"`         // Player's stack in BB

	// Player action
	Action          string  `json:"action"`             // "call", "raise", "fold"
	RaiseAmount     float64 `json:"raise_amount"`       // If action is raise, amount in BB

	// Analytics fields
	IdealAction     string  `json:"ideal_action"`       // What the optimal play should have been
	TightLoose      float64 `json:"tight_loose"`        // Player's tight/loose score for this hand (-1 to 1)
	PassiveAggressive float64 `json:"passive_aggressive"` // Player's passive/aggressive score (-1 to 1)
	IdealTightLoose float64 `json:"ideal_tight_loose"`  // Optimal tight/loose score for situation
	IdealPassiveAggressive float64 `json:"ideal_passive_aggressive"` // Optimal passive/aggressive score

	CreatedAt time.Time `json:"created_at"`
}