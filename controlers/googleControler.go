package controlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sarwanazhar/emailsender/db"
	"github.com/sarwanazhar/emailsender/models"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/oauth2"
)

type GoogleUser struct {
	ID      string `json:"id"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

var oauthStateString = "random-state" // protect against CSRF

func HandleGoogleCallback(c *gin.Context, GoogleOauthConfig *oauth2.Config) {
	state := c.Query("state")
	if state != oauthStateString {
		c.JSON(400, gin.H{"error": "invalid state"})
		return
	}

	code := c.Query("code")
	token, err := GoogleOauthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.JSON(500, gin.H{"error": "token exchange failed"})
		return
	}

	user, err := GetUserInfo(token.AccessToken)
	if err != nil {
		c.JSON(500, gin.H{"error": "user info retrieval failed"})
		return
	}

	collection := db.Collection("email-sender", "users")

	// Check if user exists
	{
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var existingUser models.User
		err := collection.FindOne(ctx, bson.M{"email": user.Email}).Decode(&existingUser)
		if err == nil {
			c.JSON(200, gin.H{"user": existingUser})
			return
		}
	}

	// Proceed with insertion
	u := models.User{
		Name:         user.Name,
		Email:        user.Email,
		PictureUrl:   user.Picture,
		Token:        token.RefreshToken,
		EmailLimit:   50,
		AiUsageLimit: 5,
		Prompt:       "",
		ResetTime:    time.Now().Add(24 * time.Hour),
	}
	{
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		res, err := collection.InsertOne(ctx, u)
		if err != nil {
			c.JSON(500, gin.H{"error": "user creation failed"})
			return
		}
		fmt.Println("Inserted ID:", res.InsertedID)
	}

	c.JSON(200, gin.H{"message": "login successful", "user": u})
}

func GetUserInfo(accessToken string) (*GoogleUser, error) {
	resp, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + accessToken)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	var user GoogleUser
	if err := json.Unmarshal(body, &user); err != nil {
		return nil, err
	}
	return &user, nil
}
