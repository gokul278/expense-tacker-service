package controller

import (
	"context"
	"expense-tracker/internal"
	"expense-tracker/model"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"os"
	"strconv"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		tokenString := parts[1]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		claims, _ := token.Claims.(jwt.MapClaims)
		userIdStr := claims["userId"].(string)
		userId, _ := primitive.ObjectIDFromHex(userIdStr)

		c.Set("userId", userId)
		c.Next()
	}
}

func CreateExpense(c *gin.Context) {
	var expense model.Expense
	if err := c.ShouldBindJSON(&expense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId := c.MustGet("userId").(primitive.ObjectID)
	expense.UserID = userId

	collection := internal.GetCollection(internal.DB, "expenses")
	result, err := collection.InsertOne(context.TODO(), expense)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create expense"})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func GetExpenses(c *gin.Context) {
	userId := c.MustGet("userId").(primitive.ObjectID)
	month := c.Query("month")
	year := c.Query("year")

	filter := bson.M{"userId": userId}
	if month != "" {
		filter["month"] = month
	}
	if year != "" {
		y, _ := strconv.Atoi(year)
		filter["year"] = y
	}

	collection := internal.GetCollection(internal.DB, "expenses")
	
	// Sort by date descending
	opts := options.Find().SetSort(bson.D{{Key: "date", Value: -1}})

	cursor, err := collection.Find(context.TODO(), filter, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch expenses"})
		return
	}
	defer cursor.Close(context.TODO())

	expenses := []model.Expense{}
	if err = cursor.All(context.TODO(), &expenses); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error decoding expenses"})
		return
	}

	c.JSON(http.StatusOK, expenses)
}

func DeleteExpense(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := primitive.ObjectIDFromHex(idStr)
	userId := c.MustGet("userId").(primitive.ObjectID)

	collection := internal.GetCollection(internal.DB, "expenses")
	_, err := collection.DeleteOne(context.TODO(), bson.M{"_id": id, "userId": userId})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete expense"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Expense deleted"})
}

func UpdateExpense(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}
	userId := c.MustGet("userId").(primitive.ObjectID)

	var expense model.Expense
	if err := c.ShouldBindJSON(&expense); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	collection := internal.GetCollection(internal.DB, "expenses")

	update := bson.M{
		"$set": bson.M{
			"name":       expense.Name,
			"amount":     expense.Amount,
			"date":       expense.Date,
			"category":   expense.Category,
			"mode":       expense.Mode,
			"month":      expense.Month,
			"year":       expense.Year,
			"tag":        expense.Tag,
			"recurring":  expense.Recurring,
			"notes":      expense.Notes,
			"fundSource": expense.FundSource,
		},
	}

	_, err = collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": id, "userId": userId},
		update,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update expense"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Expense updated"})
}
