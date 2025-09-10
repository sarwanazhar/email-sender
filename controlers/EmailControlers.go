package controlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/revrost/go-openrouter"
	"github.com/sarwanazhar/emailsender/db"
	"github.com/sarwanazhar/emailsender/libs"
	"github.com/sarwanazhar/emailsender/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AddEmails(c *gin.Context) {
	// Define a struct to hold the email data from the request body.
	type E struct {
		EmailAdress string `json:"email"`
		Prompt      string `json:"prompt"`
	}

	// Define a struct to hold the request body, which contains the user's ID and the list of emails to add.
	type Body struct {
		Emails []E    `json:"emails"`
		Id     string `json:"id"`
	}

	// Access the "users" and "emails" collections in the "email-sender" database.
	usersCollection := db.Collection("email-sender", "users")
	emailsCollection := db.Collection("email-sender", "emails")

	// Bind the JSON request body to the 'body' struct.  Returns an error if binding fails.
	var body Body
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert the user ID from a hexadecimal string to a MongoDB ObjectID.  Returns an error if the conversion fails.
	objectId, err := primitive.ObjectIDFromHex(body.Id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Define a variable to hold the user data.
	var user models.User

	// Find the user in the database by their ObjectID.  Returns an error if the user is not found.
	err = usersCollection.FindOne(context.Background(), bson.M{"_id": objectId}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check if the number of emails to add exceeds the user's email limit.
	emailCount := len(body.Emails)
	if emailCount > user.EmailLimit {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email limit exceeded"})
		return
	}

	// Convert the list of email data to a list of Email models, setting the 'Sent' field to false.
	var newEmails []models.Email
	for _, e := range body.Emails {
		newEmails = append(newEmails, models.Email{
			UserID:       objectId,
			EmailAddress: e.EmailAdress,
			Prompt:       &e.Prompt,
			Sent:         false,
		})
	}

	// Convert the list of Email models to a list of interfaces for insertion into the database.
	var insertedEmails []interface{}
	for _, email := range newEmails {
		insertedEmails = append(insertedEmails, email)
	}

	// Insert the new emails into the "emails" collection.  Returns an error if the insertion fails.
	_, err = emailsCollection.InsertMany(context.Background(), insertedEmails)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert emails"})
		return
	}

	// Update the user's email limit in the "users" collection.
	update := bson.M{
		"$set": bson.M{
			"email_limit": user.EmailLimit - emailCount,
		},
	}

	// Update the user in the database with the new email limit.  Returns an error if the update fails.
	_, err = usersCollection.UpdateOne(context.Background(), bson.M{"_id": objectId}, update)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	// Return a success message with the number of emails added and the remaining email limit.
	c.JSON(http.StatusOK, gin.H{
		"message":     "Emails added successfully",
		"emailsLeft":  user.EmailLimit - emailCount,
		"emailsAdded": newEmails,
	})
}

// GenerateEmails calls the openrouter API to generate email subjects and bodies for emails in the user's email list that haven't been sent or generated yet.
func GenerateEmails(c *gin.Context, client *openrouter.Client) {
	// Access the "users" collection in the "email-sender" database.
	usersCollection := db.Collection("email-sender", "users")   //User Collection
	emailsCollection := db.Collection("email-sender", "emails") //Email Collection

	// Define a struct to hold the request body, which contains the user's ID.
	var body struct {
		Id string `json:"id"`
	}

	// Bind the JSON request body to the 'body' struct.  Returns an error if binding fails.
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert the user ID from a hexadecimal string to a MongoDB ObjectID.  Returns an error if the conversion fails.
	objectId, err := primitive.ObjectIDFromHex(body.Id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Define a variable to hold the user data.
	var user models.User

	// Find the user in the database by their ObjectID.  Returns an error if the user is not found.
	if err := usersCollection.FindOne(context.Background(), bson.M{"_id": objectId}).Decode(&user); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Define filter to find emails for the user.
	filter := bson.M{
		"user_id": objectId,
	}

	// Find emails that match the filter.
	cursor, err := emailsCollection.Find(context.Background(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to find emails"})
		return
	}
	defer cursor.Close(context.Background())

	// Decode the emails into a slice.
	var emails []models.Email
	if err := cursor.All(context.Background(), &emails); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode emails"})
		return
	}

	// Filter out emails that already have generated content
	var eligibleEmails []models.Email
	for _, email := range emails {
		if email.AiGeneratedSubject == nil || *email.AiGeneratedSubject == "" || email.AiGeneratedBody == nil || *email.AiGeneratedBody == "" {
			eligibleEmails = append(eligibleEmails, email)
		}
	}

	// If there are no eligible emails to generate, return an error.
	if len(eligibleEmails) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No eligible emails to generate"})
		return
	}

	// Prepare email data for the AI model.
	var emailData []map[string]interface{}
	for _, email := range eligibleEmails {
		entry := map[string]interface{}{
			"email": email.EmailAddress,
		}
		if email.Prompt != nil {
			entry["prompt"] = *email.Prompt
		}
		emailData = append(emailData, entry)
	}

	// Marshal the email data into a JSON string.
	emailListJSON, err := json.Marshal(emailData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal email data"})
		return
	}

	// Convert the JSON string to a string.
	userPrompt := string(emailListJSON)

	// Call the openrouter API to generate the email content.
	resp, err := client.CreateChatCompletion(context.Background(), openrouter.ChatCompletionRequest{
		Model: "microsoft/mai-ds-r1:free",
		Messages: []openrouter.ChatCompletionMessage{
			{
				Role: openrouter.ChatMessageRoleSystem,
				Content: openrouter.Content{Text: `
				You are a professional email writer. You will receive a JSON list of recipients with "email" and optionally "prompt". For each recipient: - Always write a complete, natural email with NO placeholders (never use things like [Name or [Your Company]). - Extract the recipient's name from the email address if possible. If it's something like support@ or sales@, use "Hey Support Team" or "Hey Sales Team". - If a "prompt" is given, use it to guide the subject and body tone. - If no prompt, write a professional, polite email relevant to the recipient. Your output MUST be valid JSON only. Do not include extra text or markdown. The schema for each email: { "subject": "string", "body": "string", "to": "recipient@example.com", "cc": "", "bcc": "", "prompt_to_generate_mail": "" } The full output must be a JSON object, with keys like "email1", "email2", etc.
				`},
			},
			{
				Role:    openrouter.ChatMessageRoleUser,
				Content: openrouter.Content{Text: userPrompt},
			},
		},
	})

	// If the API call fails, return an error.
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create chat completion"})
		return
	}

	// Get raw text
	final := resp.Choices[0].Message.Content.Text

	// Remove markdown code fences if present
	final = strings.TrimSpace(final)
	final = strings.TrimPrefix(final, "```json")
	final = strings.TrimPrefix(final, "```")
	final = strings.TrimSuffix(final, "```")
	final = strings.TrimSpace(final)

	// Try parsing JSON
	var parsed map[string]map[string]string
	if err := json.Unmarshal([]byte(final), &parsed); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Model did not return valid JSON",
			"raw":   final,
		})
		return
	}

	// Map the AI response to the email structure
	aiEmails := libs.MapAiResponseToEmails(parsed, objectId)

	// Update the emails in the database
	for _, aiEmail := range aiEmails {
		filter := bson.M{"user_id": objectId, "email_address": aiEmail.EmailAddress}
		update := bson.M{"$set": bson.M{"ai_generated_subject": aiEmail.AiGeneratedSubject, "ai_generated_body": aiEmail.AiGeneratedBody}}

		_, err := emailsCollection.UpdateOne(context.Background(), filter, update)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update emails"})
			return
		}
	}

	// Return the generated emails in the response.
	c.JSON(200, emails) //Returning original emails for now.  Consider returning the updated ones.
}

func GetEmailsByUserId(c *gin.Context) {
	userId := c.Param("id")
	emailsCollection := db.Collection("email-sender", "emails") //Email Collection

	objectId, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Define a filter to find emails for the given user ID.
	filter := bson.M{"user_id": objectId}

	// Find emails that match the filter.
	cursor, err := emailsCollection.Find(context.Background(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to find emails"})
		return
	}
	defer cursor.Close(context.Background())

	// Decode the emails into a slice.
	var userEmails []models.Email
	if err := cursor.All(context.Background(), &userEmails); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode emails"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"emails": userEmails})
}
