package services

import (
	"time"

	"github.com/izzydoesit/omaha-backend/internal/models"
	"gorm.io/gorm"
)

// TrainingStats represents aggregated statistics for a user
type TrainingStats struct {
	TotalHands       int                `json:"total_hands"`
	FoldRate         float64            `json:"fold_rate"`
	CallRate         float64            `json:"call_rate"`
	RaiseRate        float64            `json:"raise_rate"`
	AvgTightLoose    float64            `json:"avg_tight_loose"`
	AvgPassiveAggressive float64       `json:"avg_passive_aggressive"`
	ByPosition       map[string]*PositionStats `json:"by_position"`
	RecentHands      []models.Hand      `json:"recent_hands"`
}

// PositionStats represents statistics for a specific position
type PositionStats struct {
	Hands        int     `json:"hands"`
	FoldRate     float64 `json:"fold_rate"`
	CallRate     float64 `json:"call_rate"`
	RaiseRate    float64 `json:"raise_rate"`
	AvgTightLoose float64 `json:"avg_tight_loose"`
	AvgPassiveAggressive float64 `json:"avg_passive_aggressive"`
}

// GetTrainingStats calculates comprehensive training statistics for a user
func GetTrainingStats(db *gorm.DB, userID string, startDate, endDate time.Time) (*TrainingStats, error) {
	var hands []models.Hand

	query := db.Where("user_id = ?", userID)
	if !startDate.IsZero() {
		query = query.Where("created_at >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("created_at <= ?", endDate)
	}

	if err := query.Order("created_at desc").Find(&hands).Error; err != nil {
		return nil, err
	}

	stats := &TrainingStats{
		TotalHands: len(hands),
		ByPosition: make(map[string]*PositionStats),
		RecentHands: hands,
	}

	if len(hands) == 0 {
		return stats, nil
	}

	// Calculate overall statistics
	var folds, calls, raises int
	var totalTightLoose, totalPassiveAggressive float64

	// Position-based tracking
	positionCounts := make(map[string]map[string]int) // position -> action -> count
	positionTightLoose := make(map[string]float64)
	positionPassiveAggressive := make(map[string]float64)

	for _, hand := range hands {
		// Overall action counts
		switch hand.Action {
		case "fold":
			folds++
		case "call":
			calls++
		case "raise":
			raises++
		}

		totalTightLoose += hand.TightLoose
		totalPassiveAggressive += hand.PassiveAggressive

		// Position-specific tracking
		if _, exists := positionCounts[hand.Position]; !exists {
			positionCounts[hand.Position] = make(map[string]int)
		}
		positionCounts[hand.Position][hand.Action]++
		positionTightLoose[hand.Position] += hand.TightLoose
		positionPassiveAggressive[hand.Position] += hand.PassiveAggressive
	}

	// Calculate overall rates
	total := float64(len(hands))
	stats.FoldRate = float64(folds) / total
	stats.CallRate = float64(calls) / total
	stats.RaiseRate = float64(raises) / total
	stats.AvgTightLoose = totalTightLoose / total
	stats.AvgPassiveAggressive = totalPassiveAggressive / total

	// Calculate position-specific stats
	for position, actionCounts := range positionCounts {
		posTotal := float64(actionCounts["fold"] + actionCounts["call"] + actionCounts["raise"])
		stats.ByPosition[position] = &PositionStats{
			Hands:        int(posTotal),
			FoldRate:     float64(actionCounts["fold"]) / posTotal,
			CallRate:     float64(actionCounts["call"]) / posTotal,
			RaiseRate:    float64(actionCounts["raise"]) / posTotal,
			AvgTightLoose: positionTightLoose[position] / posTotal,
			AvgPassiveAggressive: positionPassiveAggressive[position] / posTotal,
		}
	}

	return stats, nil
}

// GetHandsInTimeRange retrieves hands within a specific time range
func GetHandsInTimeRange(db *gorm.DB, userID string, startDate, endDate time.Time) ([]models.Hand, error) {
	var hands []models.Hand
	err := db.Where("user_id = ? AND created_at >= ? AND created_at <= ?", userID, startDate, endDate).
		Order("created_at desc").
		Find(&hands).Error
	return hands, err
}
