package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email    string             `bson:"email" json:"email"`
	Password string             `bson:"password" json:"-"`
}

type Expense struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"userId" json:"userId"`
	Name      string             `bson:"name" json:"name"`
	Amount    float64            `bson:"amount" json:"amount"`
	Date      time.Time          `bson:"date" json:"date"`
	Category  string             `bson:"category" json:"category"`
	Mode      string             `bson:"mode" json:"mode"`
	Month     string             `bson:"month" json:"month"`
	Year      int                `bson:"year" json:"year"`
	Tag       string             `bson:"tag" json:"tag"`
	Recurring  bool               `bson:"recurring" json:"recurring"`
	Notes      string             `bson:"notes" json:"notes"`
	FundSource string             `bson:"fundSource" json:"fundSource"` // "current" or "passive"
}

type Budget struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID        primitive.ObjectID `bson:"userId" json:"userId"`
	Month         string             `bson:"month" json:"month"`
	Year          int                `bson:"year" json:"year"`
	Income        float64            `bson:"income" json:"income"`
	SavingsTarget float64            `bson:"savingsTarget" json:"savingsTarget"`
}

type VaultTransaction struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      primitive.ObjectID `bson:"userId" json:"userId"`
	Name        string             `bson:"name" json:"name"`
	Amount      float64            `bson:"amount" json:"amount"`
	Type        string             `bson:"type" json:"type"` // "deposit", "withdrawal", "expense"
	Category    string             `bson:"category" json:"category"`
	Mode        string             `bson:"mode" json:"mode"`
	Tag         string             `bson:"tag" json:"tag"`
	Recurring   bool               `bson:"recurring" json:"recurring"`
	Notes       string             `bson:"notes" json:"notes"`
	Date        time.Time          `bson:"date" json:"date"`
}
