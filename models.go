package main

import "time"

type Media struct {
	Title     string    `bson:"title" json:"title"`
	Medium    string    `bson:"medium" json:"medium"`
	Rating    *int      `bson:"rating,omitempty" json:"rating,omitempty"`
	Completed bool      `bson:"completed" json:"completed"`
	CreatedAt time.Time `bson:"createdat" json:"createdat"`
	UpdatedAt time.Time `bson:"updatedat" json:"updatedat"`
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
