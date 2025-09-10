package libs

import (
	"github.com/sarwanazhar/emailsender/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func MapAiResponseToEmails(aiResp map[string]map[string]string, userID primitive.ObjectID) []models.Email {
	var emails []models.Email

	for _, v := range aiResp {
		subject := v["subject"]
		body := v["body"]
		to := v["to"]
		prompt := v["prompt"]
		emails = append(emails, models.Email{
			UserID:             userID,
			AiGeneratedSubject: &subject,
			AiGeneratedBody:    &body,
			Prompt:             &prompt,
			EmailAddress:       to,
			Sent:               false,
		})
	}

	return emails
}
