package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("error loading .env file: %v", err)
	}

	var uri string
	if uri = os.Getenv("MONGODB_URI"); uri == "" {
		log.Fatal("env variable 'MONGODB_URI' is unset")
	}

	var dbName string
	if dbName = os.Getenv("DATABASE_NAME"); dbName == "" {
		log.Fatal("env variable 'DATABASE_NAME' is unset")
	}

	// Defines the options for the MongoDB client
	opts := options.Client().ApplyURI(uri).SetCompressors([]string{"zstd"})

	// Creates a new client and connects to the server
	client, err := mongo.Connect(opts)
	if err != nil {
		log.Fatalf("error connecting to mongo: %v", err)
	}
	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			log.Fatalf("error disconnecting to mongo: %v", err)
		}
	}()

	// Sends a ping to confirm a successful connection
	var result bson.M
	if err := client.Database("admin").RunCommand(context.TODO(), bson.D{{Key: "ping", Value: 1}}).Decode(&result); err != nil {
		log.Fatalf("error pinging mongo: %v", err)
	}
	fmt.Println("Pinged your deployment. You successfully connected to MongoDB!")

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	mediaHandler := &MediaHandler{
		mediaCollection: client.Database(dbName).Collection("media"),
	}

	indexModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "title", Value: 1},
			{Key: "medium", Value: 1},
		},
		Options: options.Index().
			SetUnique(true).
			SetCollation(&options.Collation{Locale: "en", Strength: 2}),
	}

	if _, err := mediaHandler.mediaCollection.Indexes().CreateOne(context.TODO(), indexModel); err != nil {
		log.Fatalf("failed to create unique index: %v", err)
	}

	r.POST("/media", mediaHandler.Create)        // POST add new media
	r.GET("/media", mediaHandler.GetAll)         // GET retrieve all media
	r.GET("/media/:id", mediaHandler.GetByID)    // GET retive media by id
	r.PATCH("/media/:id", mediaHandler.Update)   // PATCH update media with id
	r.DELETE("/media/:id", mediaHandler.Delete)  // DELETE delete media with id
	r.GET("/media/stats", mediaHandler.GetStats) // GET retrieve # of media, # completed, & avg rating

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
