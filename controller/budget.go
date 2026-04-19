package controller

import (
	"context"
	"expense-tracker/internal"
	"expense-tracker/model"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func SetBudget(c *gin.Context) {
	var budget model.Budget
	if err := c.ShouldBindJSON(&budget); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId := c.MustGet("userId").(primitive.ObjectID)
	budget.UserID = userId

	collection := internal.GetCollection(internal.DB, "budgets")
	
	filter := bson.M{"userId": userId, "month": budget.Month, "year": budget.Year}
	update := bson.M{"$set": budget}
	opts := options.Update().SetUpsert(true)

	_, err := collection.UpdateOne(context.TODO(), filter, update, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save budget"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Budget saved"})
}

func GetBudget(c *gin.Context) {
	userId := c.MustGet("userId").(primitive.ObjectID)
	month := c.Query("month")
	yearStr := c.Query("year")
	year, _ := strconv.Atoi(yearStr)

	if month == "" || year == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Month and year are required"})
		return
	}

	collection := internal.GetCollection(internal.DB, "budgets")
	var budget model.Budget
	err := collection.FindOne(context.TODO(), bson.M{"userId": userId, "month": month, "year": year}).Decode(&budget)
	if err != nil {
		// Return default budget if not found
		c.JSON(http.StatusOK, model.Budget{Month: month, Year: year, Income: 0, SavingsTarget: 0})
		return
	}

	c.JSON(http.StatusOK, budget)
}
