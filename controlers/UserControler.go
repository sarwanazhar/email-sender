package controlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sarwanazhar/emailsender/db"
	"github.com/sarwanazhar/emailsender/models"
	"go.mongodb.org/mongo-driver/bson"
)

func GetAllUser(c *gin.Context) {
	collection := db.Collection("email-sender", "users")

	// Define a filter to match all documents.  bson.M{} matches everything.
	filter := bson.M{}

	// Define a slice to hold the results.
	var users []models.User

	// Find all documents matching the filter.  Pass the context and filter.
	cursor, err := collection.Find(context.Background(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(context.Background())

	// Iterate through the cursor and decode each document into a User struct.
	for cursor.Next(context.Background()) {
		var user models.User
		if err := cursor.Decode(&user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		users = append(users, user)
	}

	// Check if any errors occurred during cursor iteration.
	if err := cursor.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return the slice of users as a JSON response.
	c.JSON(http.StatusOK, gin.H{"users": users})
}
