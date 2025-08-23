package deduple

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/sadpenguinn/breaking/internal/app/breaking/entity"
	"github.com/sadpenguinn/breaking/internal/pkg/timeutils"
	"github.com/samber/lo"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type (
	Service struct {
		collection *mongo.Collection
	}
)

func New(
	collection *mongo.Collection,
) *Service {
	return &Service{
		collection: collection,
	}
}

func (s *Service) Do(ctx context.Context, newItems []entity.Inbox) error {
	cursor, err := s.collection.Find(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("collection.Find: %w", err)
	}
	defer cursor.Close(ctx)

	var items []entity.Item

	err = cursor.All(ctx, &items)
	if err != nil {
		return fmt.Errorf("cursor.All: %w", err)
	}

	newItems = lo.Filter(newItems, func(item entity.Inbox, _ int) bool {
		return !item.PublishedAt.Before(timeutils.DayOf(time.Now()).Time())
	})

	itemsByKey := lo.KeyBy(items, keyByItem)
	inboxItemsByKey := lo.KeyBy(newItems, keyByInboxItem)

	_, newKeys := lo.Difference(lo.Keys(itemsByKey), lo.Keys(inboxItemsByKey))

	newElements := lo.Map(newKeys, func(k string, _ int) any {
		item := inboxItemsByKey[k]

		return entity.Item{
			Link:        item.Link,
			Title:       item.Title,
			Content:     item.Content,
			PublishedAt: item.PublishedAt,
			Status:      entity.ItemStatusNew,
		}
	})

	if len(newElements) == 0 {
		return nil
	}

	_, err = s.collection.InsertMany(ctx, newElements)
	if err != nil {
		return fmt.Errorf("collection.InsertMany: %w", err)
	}

	return nil
}

func keyByItem(item entity.Item) string {
	return base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s-%s", item.Title, item.PublishedAt.Format(time.RFC3339))))
}

func keyByInboxItem(item entity.Inbox) string {
	return base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s-%s", item.Title, item.PublishedAt.Format(time.RFC3339))))
}
