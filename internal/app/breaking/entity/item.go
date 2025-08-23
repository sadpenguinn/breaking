package entity

import (
	"time"
)

type ItemStatus string

const (
	ItemStatusUnspecified ItemStatus = "unspecified"
	ItemStatusNew         ItemStatus = "new"
	ItemStatusRated       ItemStatus = "rated"
	ItemStatusSent        ItemStatus = "sent"
)

type Item struct {
	Link         string     `json:"link" bson:"link"`
	Title        string     `json:"title" bson:"title"`
	Content      string     `json:"content" bson:"content"`
	PublishedAt  time.Time  `json:"published_at" bson:"published_at"`
	Status       ItemStatus `json:"status" bson:"status"`
	ShortSummary *string    `json:"short_summary" bson:"short_summary"`
	Importance   *int64     `json:"importance" bson:"importance"`
}
