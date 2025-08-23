package important

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/sadpenguinn/breaking/internal/app/breaking/entity"
	"github.com/samber/lo/mutable"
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

func (s *Service) Do(ctx context.Context) ([]entity.Outbox, error) {
	cursor, err := s.collection.Find(ctx, bson.M{
		"status":     entity.ItemStatusRated,
		"importance": 10,
	})
	if err != nil {
		return nil, fmt.Errorf("collection.Find: %w", err)
	}
	defer cursor.Close(ctx)

	var items []entity.Item

	err = cursor.All(ctx, &items)
	if err != nil {
		return nil, fmt.Errorf("cursor.All: %w", err)
	}

	slices.SortFunc(items, func(a, b entity.Item) int {
		return cmp.Compare(*a.Importance, *b.Importance)
	})

	mutable.Reverse(items)

	outboxItems := make([]entity.Outbox, len(items))
	for i, item := range items {
		outboxItems[i] = entity.Outbox{
			Link:    item.Link,
			Title:   item.Title,
			Content: *item.ShortSummary,
		}
	}

	return outboxItems, nil
}
