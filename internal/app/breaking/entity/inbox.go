package entity

import (
	"time"
)

type Inbox struct {
	Link        string
	Title       string
	Content     string
	PublishedAt time.Time
}
