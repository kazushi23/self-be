package firebaseUtil

import (
	"context"
	"fmt"
	"govtech/boilerplate/config/toml"
	"log"
	"sync"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/messaging"
	"google.golang.org/api/option"
)

// Global Firebase client
var Firebase *FirebaseClient
var once sync.Once

// FirebaseClient wraps firebase.App and messaging.Client
type FirebaseClient struct {
	App       *firebase.App
	Messaging *messaging.Client
}

// Initialize Firebase client
func NewFirebaseClient() error {
	var err error
	once.Do(func() {
		conf := toml.GetConfig().Firebase
		if conf.CredentialsFile == "" {
			err = fmt.Errorf("firebase credentials file not provided in config")
			return
		}

		opt := option.WithCredentialsFile(conf.CredentialsFile)
		app, e := firebase.NewApp(context.Background(), nil, opt)
		if e != nil {
			err = fmt.Errorf("failed to initialize Firebase app: %v", e)
			return
		}

		msgClient, e := app.Messaging(context.Background())
		if e != nil {
			err = fmt.Errorf("failed to create Firebase messaging client: %v", e)
			return
		}

		Firebase = &FirebaseClient{
			App:       app,
			Messaging: msgClient,
		}

		log.Println("Firebase client initialized successfully")
	})

	return err
}

// Auto-init when package is imported
func init() {
	fmt.Println("firebase init")
	err := NewFirebaseClient()
	if err != nil {
		fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!! failed to connect Firebase client:", err)
	}
}

// SendPushNotification sends a Firebase Cloud Messaging (FCM) notification
func (f *FirebaseClient) SendPushNotification(ctx context.Context, token, title, body string, data map[string]string) error {
	if Firebase == nil || Firebase.Messaging == nil {
		if err := NewFirebaseClient(); err != nil {
			return err
		}
	}

	message := &messaging.Message{
		Token: token,
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data: data,
	}

	response, err := Firebase.Messaging.Send(ctx, message)
	if err != nil {
		fmt.Println("Firebase send error:", err)
		return err
	}

	fmt.Printf("Successfully sent message: %s\n", response)
	return nil
}

// GetFirebaseClient returns the global Firebase client (reinitializes if nil)
func GetFirebaseClient() (*FirebaseClient, error) {
	if Firebase == nil {
		if err := NewFirebaseClient(); err != nil {
			return nil, err
		}
	}
	return Firebase, nil
}

// Close cleans up Firebase resources (no-op since Firebase SDK handles it)
func (f *FirebaseClient) Close() {
	// Currently no close needed for Firebase
}
