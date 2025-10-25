package handlers

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/izzydoesit/omaha-backend/internal/models"
	"github.com/izzydoesit/omaha-backend/internal/services"
	"gorm.io/gorm"
)

// HandsHandler handles HTTP requests related to hands
type HandsHandler struct {
	DB *gorm.DB
}

// CreateHand handles POST /api/hands - Save a new hand
// @Summary Save a new hand
// @Description Save a new hand
// @Tags hands
// @Accept json
// @Produce json
// @Param hand body models.Hand true "Hand object"
// @Success 200 {object} models.Hand
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/hands [post]
func (h *HandsHandler) CreateHand(c *fiber.Ctx) error {
	var req []struct {
		Cards []string `json:"cards"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	// After parsing JWT
	claims := c.Locals("user").(map[string]interface{})
	userID := claims["sub"].(string) // "sub" is standard for user ID in JWT

	var created []models.Hand
	for _, handReq := range req {
		if len(handReq.Cards) != 4 {
			continue // skip invalid hands
		}
		hand := models.Hand{
			UserID: userID,
			Cards: strings.Join(handReq.Cards, ","),  // e.g. "As,Kd,7c,3h"
			CreatedAt: time.Now(),
		}
		if err := services.SaveHand(h.DB, &hand); err == nil {
			created = append(created, hand)
		}
	}

	if len(created) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "No valid hands were processed"})
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

// ListHands handles GET /api/hands?user_id=... List hands for a user
// @Summary List hands for a user
// @Description List hands for a user
// @Tags hands
// @Accept json
// @Produce json
// @Param user_id query string false "User ID"
// @Success 200 {array} models.Hand
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/hands [get]
func (h *HandsHandler) ListHands(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id is required"})
	}
	hands, err := services.GetHandsByUser(h.DB, userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get hands"})
	}
	return c.JSON(hands)
}

// GetTrainingStats handles GET /api/stats?user_id=...&days=7
// @Summary Get training statistics for a user
// @Description Get aggregated training statistics with optional time range filter
// @Tags stats
// @Accept json
// @Produce json
// @Param user_id query string true "User ID"
// @Param days query int false "Number of days to look back (default: 7)"
// @Success 200 {object} services.TrainingStats
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/stats [get]
func (h *HandsHandler) GetTrainingStats(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id is required"})
	}

	days := c.QueryInt("days", 7) // Default to 7 days
	endDate := time.Now()
	var startDate time.Time

	if days > 0 {
		startDate = endDate.AddDate(0, 0, -days)
	}
	// If days == 0 or negative, startDate remains zero (all time)

	stats, err := services.GetTrainingStats(h.DB, userID, startDate, endDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get stats"})
	}

	return c.JSON(stats)
}
