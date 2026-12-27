package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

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

	// POST add new media
	// GET retrieve all media
	// GET retive media by id
	// PUT update media with id
	// DELETE delete media with id

	coll := client.Database("combinedDB").Collection("media")

	r.POST("/media", func(c *gin.Context) {
		var req CreateMediaRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		now := time.Now().UTC()
		newMedia := Media{
			Title:     req.Title,
			Medium:    req.Medium,
			Rating:    req.Rating,
			Completed: req.Completed,
			CreatedAt: now,
			UpdatedAt: now,
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		result, err := coll.InsertOne(ctx, newMedia)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save media"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"id":    result.InsertedID,
			"media": newMedia,
		})
	})

	r.GET("/media", func(c *gin.Context) {

	})

	r.GET("/media/:id", func(c *gin.Context) {
		id, ok := parseObjectID(c)
		if !ok {
			return
		}

		var media Media

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		err = coll.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&media)
		if err != nil {
			if errors.Is(err, mongo.ErrNoDocuments) {
				c.JSON(http.StatusNotFound, gin.H{"error": "no media with given ID"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get media"})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"id":    id,
			"media": media,
		})
	})

	r.PUT("/media/:id", func(c *gin.Context) {
		//id := c.Param("id")
	})

	r.DELETE("/media/:id", func(c *gin.Context) {
		id, ok := parseObjectID(c)
		if !ok {
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()

		result, err := coll.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete media"})
			return
		}

		if result.DeletedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "no media with given ID"})
			return
		}

		c.Status(http.StatusNoContent)
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

func parseObjectID(c *gin.Context) (bson.ObjectID, bool) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "malformed ID"})
		return bson.NilObjectID, false
	}
	return id, true
}
