package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type MediaHandler struct {
	mediaCollection *mongo.Collection
}

func (h *MediaHandler) Create(c *gin.Context) {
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

	result, err := h.mediaCollection.InsertOne(ctx, newMedia)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save media"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":    result.InsertedID,
		"media": newMedia,
	})
}

func (h *MediaHandler) GetAll(c *gin.Context) {

}

func (h *MediaHandler) GetByID(c *gin.Context) {
	id, ok := parseObjectID(c)
	if !ok {
		return
	}

	var media Media
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	err := h.mediaCollection.FindOne(ctx, bson.D{{Key: "_id", Value: id}}).Decode(&media)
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
}

func (h *MediaHandler) Update(c *gin.Context) {

}

func (h *MediaHandler) Delete(c *gin.Context) {
	id, ok := parseObjectID(c)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	result, err := h.mediaCollection.DeleteOne(ctx, bson.D{{Key: "_id", Value: id}})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete media"})
		return
	}

	if result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "no media with given ID"})
		return
	}

	c.Status(http.StatusNoContent)
}

func parseObjectID(c *gin.Context) (bson.ObjectID, bool) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "malformed ID"})
		return bson.NilObjectID, false
	}
	return id, true
}
