package initializers

import (
	"context"
	"log"

	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var firebaseApp *firebase.App

func ConnectToFirebase() {
	var err error
	opt := option.WithAuthCredentialsFile(option.ServiceAccount, "serviceAccountKey.json")
	firebaseApp, err = firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatal("Failed to connect to firebase")
	}
}
