// Package endpoints handles the requests
package endpoints

import (
	"embed"
	"log/slog"
	"net/http"
	"time"

	"effective-mobile-test/internal/config"
	"effective-mobile-test/internal/services/subscription"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

//go:embed swagger.json
var swaggerFS embed.FS

type SubscriptionBase struct {
	Name      string    `json:"service_name" binding:"required"`
	UserID    uuid.UUID `json:"user_id" binding:"required"`
	Price     int       `json:"price" binding:"required,min=0"`
	DateStart string    `json:"date_start" binding:"required"` // format: "YYYY-MM"
	DateEnd   string    `json:"date_end"`                       // format: "YYYY-MM"
}

type CreateSubscriptionDTO struct {
	SubscriptionBase
}

type UpdateSubscriptionDTO struct {
	Name      *string    `json:"service_name"`
	UserID    *uuid.UUID `json:"user_id"`
	Price     *int       `json:"price"`
	DateStart *string    `json:"date_start"` // "YYYY-MM"
	DateEnd   *string    `json:"date_end"`   // "YYYY-MM"
}

type SumByPeriodDTO struct {
	Year        int     `form:"year" binding:"required"`
	Month       int     `form:"month" binding:"required,min=1,max=12"`
	UserID      *string `form:"user_id"`
	ServiceName *string `form:"service_name"`
}

func Init(config config.Config) {
	createRouter(config.AppPort)
}

func createRouter(port string) {
	r := gin.Default()

	// CRUD
	r.GET("/subscriptions", listEndpoint)
	r.GET("/subscriptions/:id", getEndpoint)
	r.POST("/subscriptions", createEndpoint)
	r.PUT("/subscriptions/:id", updateEndpoint)
	r.DELETE("/subscriptions/:id", deleteEndpoint)

	// Sum by period
	r.GET("/subscriptions/sum", sumByPeriodEndpoint)

	// Swagger
	r.GET("/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/doc.json")
	})
	r.GET("/swagger/doc.json", func(c *gin.Context) {
		data, err := swaggerFS.ReadFile("swagger.json")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Swagger not found"})
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", data)
	})

	err := r.Run(port)
	if err != nil {
		panic(err)
	}
}

func getEndpoint(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		slog.Warn("getEndpoint: invalid id", "id", c.Param("id"))
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid id format"})
		return
	}

	slog.Info("getEndpoint: fetching", "id", id)
	sub, err := subscription.GetSubscriptionByID(id)
	if err != nil {
		slog.Error("getEndpoint: failed", "error", err)
		c.JSON(http.StatusNotFound, gin.H{"message": "Subscription not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"subscription": sub})
}

func createEndpoint(c *gin.Context) {
	var input CreateSubscriptionDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		slog.Warn("createEndpoint: invalid input", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	// Parse date_start "YYYY-MM"
	dateStart, err := time.Parse("2006-01", input.DateStart)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid date_start format, use YYYY-MM"})
		return
	}

	var dateEnd time.Time
	if input.DateEnd != "" {
		dateEnd, err = time.Parse("2006-01", input.DateEnd)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid date_end format, use YYYY-MM"})
			return
		}
	}

	slog.Info("createEndpoint: creating", "name", input.Name, "user_id", input.UserID)
	sub, err := subscription.CreateSubscription(
		input.Name,
		input.UserID,
		dateStart,
		dateEnd,
		input.Price,
	)
	if err != nil {
		slog.Error("createEndpoint: failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Error creating subscription"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"subscription": sub})
}

func updateEndpoint(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		slog.Warn("updateEndpoint: invalid id", "id", c.Param("id"))
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid id format"})
		return
	}

	var input UpdateSubscriptionDTO
	if err := c.ShouldBindJSON(&input); err != nil {
		slog.Warn("updateEndpoint: invalid input", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	var name *string
	var userID *uuid.UUID
	var price *int
	var dateStart *time.Time
	var dateEnd *time.Time

	if input.Name != nil {
		name = input.Name
	}
	if input.UserID != nil {
		userID = input.UserID
	}
	if input.Price != nil {
		price = input.Price
	}
	if input.DateStart != nil {
		t, err := time.Parse("2006-01", *input.DateStart)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid date_start format, use YYYY-MM"})
			return
		}
		dateStart = &t
	}
	if input.DateEnd != nil {
		t, err := time.Parse("2006-01", *input.DateEnd)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid date_end format, use YYYY-MM"})
			return
		}
		dateEnd = &t
	}

	slog.Info("updateEndpoint: updating", "id", id)
	updatedSub, err := subscription.UpdateSubscription(
		id, name, userID, dateStart, dateEnd, price,
	)
	if err != nil {
		slog.Error("updateEndpoint: failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Update failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Updated successfully", "subscription": updatedSub})
}

func listEndpoint(c *gin.Context) {
	slog.Info("listEndpoint: fetching all subscriptions")
	subs, err := subscription.GetSubscriptions()
	if err != nil {
		slog.Error("listEndpoint: failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to get subscriptions"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"subscriptions": subs})
}

func deleteEndpoint(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		slog.Warn("deleteEndpoint: invalid id", "id", c.Param("id"))
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid id format"})
		return
	}

	slog.Info("deleteEndpoint: deleting", "id", id)
	if err := subscription.DeleteSubscription(id); err != nil {
		slog.Error("deleteEndpoint: failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Delete failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Deleted successfully"})
}

func sumByPeriodEndpoint(c *gin.Context) {
	var input SumByPeriodDTO
	if err := c.ShouldBindQuery(&input); err != nil {
		slog.Warn("sumByPeriodEndpoint: invalid input", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"message": "Required: year, month. Use YYYY-MM format for dates"})
		return
	}

	var userID *uuid.UUID
	if input.UserID != nil {
		parsed, err := uuid.Parse(*input.UserID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid user_id format"})
			return
		}
		userID = &parsed
	}

	slog.Info("sumByPeriodEndpoint: calculating", "year", input.Year, "month", input.Month, "user_id", userID, "service", input.ServiceName)
	total, err := subscription.SumByPeriod(input.Year, time.Month(input.Month), userID, input.ServiceName)
	if err != nil {
		slog.Error("sumByPeriodEndpoint: failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to calculate sum"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"year":  input.Year,
		"month": input.Month,
		"total": total,
	})
}
