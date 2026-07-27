package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func main() {
	ctx := context.Background()

	mongodbHost, found := os.LookupEnv("MONGODB_HOST")
	if !found {
		log.Fatal("MONGODB_HOST environment variable is not set")
	}

	mongodbPort, found := os.LookupEnv("MONGODB_PORT")
	if !found {
		log.Fatal("MONGODB_PORT environment variable is not set")
	}

	mongodbUser, found := os.LookupEnv("MONGODB_USER")
	if !found {
		log.Fatal("MONGODB_USER environment variable is not set")
	}

	mongodbPassword, found := os.LookupEnv("MONGODB_PASSWORD")
	if !found {
		mongodbPasswordFile, found := os.LookupEnv("MONGODB_PASSWORD_FILE")
		if found {
			passwordBytes, err := os.ReadFile(mongodbPasswordFile)
			if err != nil {
				log.Fatalf("failed to read MONGODB_PASSWORD_FILE: %v", err)
			}
			mongodbPassword = string(passwordBytes)
		} else {
			log.Fatal("MONGODB_PASSWORD environment variable is not set")
		}
	}

	connectionString := fmt.Sprintf("mongodb://%s:%s@%s:%s", mongodbUser, url.QueryEscape(mongodbPassword), mongodbHost, mongodbPort)

	client, err := mongo.Connect(options.Client().ApplyURI(connectionString))
	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v, Password raw: %q, Password escaped: %q", err, mongodbPassword, url.QueryEscape(mongodbPassword))
	}
	defer func() {
		if err = client.Disconnect(context.Background()); err != nil {
			log.Fatalf("failed to disconnect from MongoDB: %v", err)
		}
	}()

	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		log.Fatalf("failed to ping MongoDB: %v", err)
	}

	collection := client.Database("test").Collection("test")

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		rootHandler(c, collection)
	})

	r.GET("/healthz", func(c *gin.Context) {
		healthHandler(c, client)
	})

	r.GET("/logs", func(c *gin.Context) {
		logsHandler(c, collection)
	})

	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
