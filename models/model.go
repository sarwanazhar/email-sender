package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID `json:"_id" bson:"_id,omitempty"`
	Name         string             `json:"name" bson:"name"`
	Email        string             `json:"email" bson:"email"`
	PictureUrl   string             `json:"picture" bson:"picture"`
	EmailLimit   int                `json:"email_limit" bson:"email_limit"`
	AiUsageLimit int                `json:"ai_usage_limit" bson:"ai_usage_limit"`
	Prompt       string             `json:"prompt" bson:"prompt"`
	Token        string             `json:"token" bson:"token"`
	ResetTime    time.Time          `json:"reset_time" bson:"reset_time"`
}

type Email struct {
	ID                 primitive.ObjectID `json:"_id" bson:"_id,omitempty"`
	UserID             primitive.ObjectID `json:"user_id" bson:"user_id"`
	AiGeneratedSubject *string            `json:"ai_generated_subject" bson:"ai_generated_subject"`
	AiGeneratedBody    *string            `json:"ai_generated_body" bson:"ai_generated_body"`
	Prompt             *string            `json:"prompt" bson:"prompt"`
	Sent               bool               `json:"sent" bson:"sent"`
	EmailAddress       string             `json:"email_address" bson:"email_address"`
}
