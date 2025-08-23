package rss

import (
	"context"
	"fmt"
	"time"

	rss "github.com/mmcdole/gofeed"
	"github.com/sadpenguinn/breaking/internal/app/breaking/entity"
)

var (
	rssReadTimeout = 60 * time.Second
)

type (
	Service struct {
		subscriptions []string
	}
)

func New(
	subscriptions []string,
) *Service {
	return &Service{
		subscriptions: subscriptions,
	}
}

func (s *Service) ReadAll(ctx context.Context) ([]entity.Inbox, error) {
	inboxItems := make([]entity.Inbox, 0, 50)

	for _, subscription := range s.subscriptions {
		feed, err := s.readOne(ctx, subscription)
		if err != nil {
			return nil, fmt.Errorf("readOne: %w", err)
		}

		for _, item := range feed.Items {
			if item.PublishedParsed == nil {
				return nil, fmt.Errorf("item has no published date: %s, %s", item.Title, item.Link)
			}

			inboxItems = append(inboxItems, entity.Inbox{
				Link:        item.Link,
				Title:       item.Title,
				Content:     item.Content,
				PublishedAt: *item.PublishedParsed,
			})
		}
	}

	return inboxItems, nil
}

func (s *Service) readOne(ctx context.Context, subscription string) (*rss.Feed, error) {
	ctx, cancel := context.WithTimeout(context.Background(), rssReadTimeout)
	defer cancel()

	parser := rss.NewParser()
	feed, err := parser.ParseURLWithContext(subscription, ctx)
	if err != nil {
		return nil, fmt.Errorf("parser.ParseURLWithContext: %w", err)
	}
	return feed, nil
}
