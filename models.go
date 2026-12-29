package main

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Media struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title     string        `bson:"title" json:"title"`
	Medium    string        `bson:"medium" json:"medium"`
	Rating    *int          `bson:"rating,omitempty" json:"rating,omitempty"`
	Completed bool          `bson:"completed" json:"completed"`
	CreatedAt time.Time     `bson:"createdat" json:"createdat"`
	UpdatedAt time.Time     `bson:"updatedat" json:"updatedat"`
}

type CreateMediaRequest struct {
	Title     string `json:"title" binding:"required,min=1,max=100"`
	Medium    string `json:"medium" binding:"required,oneof=movie show game book anime manga"`
	Rating    *int   `json:"rating" binding:"omitempty,gte=0,lte=10"`
	Completed bool   `json:"completed"`
}

type UpdateMediaRequest struct {
	Title     *string `json:"title" binding:"omitempty,min=1,max=100"`
	Medium    *string `json:"medium" binding:"omitempty,oneof=movie show game book anime manga"`
	Rating    *int    `json:"rating" binding:"omitempty,gte=0,lte=10"`
	Completed *bool   `json:"completed"`
}

type ListMediaQuery struct {
	Page      int64   `form:"page,default=1" binding:"min=1"`
	Limit     int64   `form:"limit,default=20" binding:"min=1,max=100"`
	Title     *string `form:"title" binding:"omitempty"`
	Medium    *string `form:"medium" binding:"omitempty,oneof=movie show game book anime manga"`
	Completed *bool   `form:"completed"`
	SortBy    string  `form:"sort_by,default=createdat" binding:"oneof=createdat updatedat rating title"`
	Order     string  `form:"order,default=desc" binding:"oneof=asc desc"`
}

type MediaStats struct {
	TotalMedia     int64    `bson:"total_number_of_media" json:"total_number_of_media"`
	TotalCompleted int64    `bson:"total_completed" json:"total_completed"`
	AvgRating      *float64 `bson:"avg_rating" json:"avg_rating"`
}
