package controller

import (
	"context"
	"expense-tracker/internal"
	"expense-tracker/model"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// GetVaultBalance calculates the current passive balance from transaction history
func GetVaultBalance(c *gin.Context) {
	userId := c.MustGet("userId").(primitive.ObjectID)
	
	collection := internal.GetCollection(internal.DB, "vault_transactions")
	
	pipeline := []bson.M{
		{"$match": bson.M{"userId": userId}},
		{"$group": bson.M{
			"_id": nil,
			"total": bson.M{"$sum": bson.M{
				"$cond": bson.M{
					"if":   bson.M{"$eq": bson.A{"$type", "deposit"}},
					"then": "$amount",
					"else": bson.M{"$multiply": bson.A{"$amount", -1}},
				},
			}},
		}},
	}

	cursor, err := collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not calculate balance"})
		return
	}
	defer cursor.Close(context.TODO())

	var result []bson.M
	if err := cursor.All(context.TODO(), &result); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error decoding balance"})
		return
	}

	total := 0.0
	if len(result) > 0 {
		if val, ok := result[0]["total"].(float64); ok {
			total = val
		} else if intVal, ok := result[0]["total"].(int32); ok {
			total = float64(intVal)
		} else if intVal, ok := result[0]["total"].(int64); ok {
			total = float64(intVal)
		}
	}

	c.JSON(http.StatusOK, gin.H{"balance": total})
}

// UpdateVaultBalance adds or subtracts from the passive savings with full metadata
func UpdateVaultBalance(c *gin.Context) {
	var tx model.VaultTransaction
	if err := c.ShouldBindJSON(&tx); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId := c.MustGet("userId").(primitive.ObjectID)
	tx.UserID = userId
	if tx.Date.IsZero() {
		tx.Date = time.Now()
	}

	// Determine transaction type and ensure positive amount for storage (optional, but consistent with current logic)
	// Actually, the user provides Type in the request now from the UI buttons.
	if tx.Type == "" {
		tx.Type = "deposit"
		if tx.Amount < 0 {
			tx.Type = "withdrawal"
		}
	}
	
	if tx.Amount < 0 {
		tx.Amount = -tx.Amount
	}

	collection := internal.GetCollection(internal.DB, "vault_transactions")
	_, err := collection.InsertOne(context.TODO(), tx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not log vault transaction"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Vault transaction successfully recorded"})
}

// GetVaultHistory returns all vault transactions for the user
func GetVaultHistory(c *gin.Context) {
	userId := c.MustGet("userId").(primitive.ObjectID)
	
	collection := internal.GetCollection(internal.DB, "vault_transactions")
	opts := options.Find().SetSort(bson.D{{Key: "date", Value: -1}})
	
	cursor, err := collection.Find(context.TODO(), bson.M{"userId": userId}, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch history"})
		return
	}
	defer cursor.Close(context.TODO())

	var history []model.VaultTransaction
	if err := cursor.All(context.TODO(), &history); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error decoding history"})
		return
	}

	c.JSON(http.StatusOK, history)
}

// DeleteVaultTransaction removes a history entry
func DeleteVaultTransaction(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := primitive.ObjectIDFromHex(idStr)
	userId := c.MustGet("userId").(primitive.ObjectID)

	collection := internal.GetCollection(internal.DB, "vault_transactions")
	_, err := collection.DeleteOne(context.TODO(), bson.M{"_id": id, "userId": userId})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete record"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Record deleted"})
}

// UpdateVaultTransaction updates an existing vault transaction
func UpdateVaultTransaction(c *gin.Context) {
	idStr := c.Param("id")
	id, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}
	userId := c.MustGet("userId").(primitive.ObjectID)

	var tx model.VaultTransaction
	if err := c.ShouldBindJSON(&tx); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if tx.Amount < 0 {
		tx.Amount = -tx.Amount
	}

	collection := internal.GetCollection(internal.DB, "vault_transactions")

	update := bson.M{
		"$set": bson.M{
			"name":      tx.Name,
			"amount":    tx.Amount,
			"type":      tx.Type,
			"category":  tx.Category,
			"mode":      tx.Mode,
			"recurring": tx.Recurring,
			"notes":     tx.Notes,
			"date":      tx.Date,
		},
	}

	_, err = collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": id, "userId": userId},
		update,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update record"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Record updated"})
}
