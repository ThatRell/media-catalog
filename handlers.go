package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type MediaHandler struct {
	mediaCollection *mongo.Collection
}

func (h *MediaHandler) Create(c *gin.Context) {
	var req CreateMediaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBindError(c, err)
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error:": "title cannot be blank"})
		return
	}

	now := time.Now().UTC()
	newMedia := Media{
		ID:        bson.NewObjectID(),
		Title:     req.Title,
		Medium:    req.Medium,
		Rating:    req.Rating,
		Completed: req.Completed,
		CreatedAt: now,
		UpdatedAt: now,
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	_, err := h.mediaCollection.InsertOne(ctx, newMedia)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "failed to save media: duplicate title"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save media"})
		}
		return
	}

	c.JSON(http.StatusCreated, newMedia)
}

func (h *MediaHandler) GetAll(c *gin.Context) {
	var query ListMediaQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		handleBindError(c, err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	filter := bson.D{}
	if query.Title != nil {
		escaped := regexp.QuoteMeta(*query.Title)
		filter = append(filter, bson.E{Key: "title", Value: bson.Regex{Pattern: escaped, Options: "i"}})
	}
	if query.Medium != nil {
		filter = append(filter, bson.E{Key: "medium", Value: *query.Medium})
	}
	if query.Completed != nil {
		filter = append(filter, bson.E{Key: "completed", Value: *query.Completed})
	}

	sortDir := -1 // sort direction
	if query.Order == "asc" {
		sortDir = 1
	}

	sort := bson.D{{Key: query.SortBy, Value: sortDir}}

	if query.SortBy != "createdat" {
		sort = append(sort, bson.E{Key: "createdat", Value: -1}) // secondary sort for pagination
	}

	skip := (query.Page - 1) * query.Limit
	opts := options.Find().SetSort(sort).SetLimit(query.Limit).SetSkip(skip)

	cursor, err := h.mediaCollection.Find(ctx, filter, opts)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch media"})
		return
	}
	defer cursor.Close(ctx)

	mediaList := make([]Media, 0)
	if err = cursor.All(ctx, &mediaList); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode media"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"page":  query.Page,
		"limit": query.Limit,
		"data":  mediaList,
	})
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
			c.JSON(http.StatusNotFound, gin.H{"error": "no media with given id"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get media"})
		}
		return
	}

	c.JSON(http.StatusOK, media)
}

func (h *MediaHandler) Update(c *gin.Context) {
	id, ok := parseObjectID(c)
	if !ok {
		return
	}

	var req UpdateMediaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleBindError(c, err)
		return
	}

	setFields := bson.D{}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be blank"})
			return
		}

		setFields = append(setFields, bson.E{Key: "title", Value: title})
	}
	if req.Medium != nil {
		setFields = append(setFields, bson.E{Key: "medium", Value: *req.Medium})
	}
	if req.Rating != nil {
		setFields = append(setFields, bson.E{Key: "rating", Value: *req.Rating})
	}
	if req.Completed != nil {
		setFields = append(setFields, bson.E{Key: "completed", Value: *req.Completed})
	}

	if len(setFields) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "no fields provided to update"})
		return
	}

	setFields = append(setFields, bson.E{Key: "updatedat", Value: time.Now().UTC()})
	update := bson.D{{Key: "$set", Value: setFields}}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: id}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updatedMedia Media
	err := h.mediaCollection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedMedia)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "no media with given id"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update media"})
		}
		return
	}

	c.JSON(http.StatusOK, updatedMedia)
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
		c.JSON(http.StatusNotFound, gin.H{"error": "no media with given id"})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *MediaHandler) GetStats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	pipeline := mongo.Pipeline{
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: nil},
			{Key: "total_number_of_media", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "total_completed", Value: bson.D{
				{Key: "$sum", Value: bson.D{
					{Key: "$cond", Value: bson.A{"$completed", 1, 0}},
				}},
			}},
			{Key: "avg_rating", Value: bson.D{{Key: "$avg", Value: "$rating"}}},
		}}},
	}

	cursor, err := h.mediaCollection.Aggregate(ctx, pipeline)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve stats"})
		return
	}
	defer cursor.Close(ctx)

	var results []MediaStats
	if err := cursor.All(ctx, &results); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode stats"})
		return
	}

	if len(results) == 0 {
		c.JSON(http.StatusOK, MediaStats{})
		return
	}

	c.JSON(http.StatusOK, results[0])
}

func parseObjectID(c *gin.Context) (bson.ObjectID, bool) {
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "malformed id"})
		return bson.NilObjectID, false
	}
	return id, true
}

func handleBindError(c *gin.Context, err error) {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var valErrs validator.ValidationErrors

	switch {
	case errors.As(err, &syntaxErr):
		c.JSON(http.StatusBadRequest, gin.H{"error": "malformed JSON body"})
	case errors.As(err, &typeErr):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("invalid type for field '%s'", typeErr.Field),
		})
	case errors.As(err, &valErrs):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("validation failed on field '%s'", valErrs[0].Field()),
		})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
	}
}
