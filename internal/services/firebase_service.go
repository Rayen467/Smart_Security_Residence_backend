package services

import (
	"context"
	"log"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"

	"smart-security-residence-backend/internal/config"
)

var firebaseAuthClient *auth.Client

func InitFirebase(cfg config.Config) {
	ctx := context.Background()

	opt := option.WithCredentialsFile(cfg.FirebaseServiceAccountPath)

	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Fatal("Failed to initialize Firebase app: ", err)
	}

	client, err := app.Auth(ctx)
	if err != nil {
		log.Fatal("Failed to initialize Firebase Auth client: ", err)
	}

	firebaseAuthClient = client

	log.Println("Firebase Admin initialized successfully")
}

func VerifyIDToken(idToken string) (*auth.Token, error) {
	ctx := context.Background()

	return firebaseAuthClient.VerifyIDToken(ctx, idToken)
}
