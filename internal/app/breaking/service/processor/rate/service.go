package rate

import (
	"context"
	"fmt"

	"github.com/sadpenguinn/breaking/internal/app/breaking/entity"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/ai/openai"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type (
	Ai interface {
		Rate(ctx context.Context, item entity.Item) (openai.Result, error)
	}

	Service struct {
		collection *mongo.Collection
		ai         Ai
	}
)

func New(
	collection *mongo.Collection,
	ai Ai,
) *Service {
	return &Service{
		collection: collection,
		ai:         ai,
	}
}

func (s *Service) Do(ctx context.Context) error {
	cursor, err := s.collection.Find(ctx, bson.M{
		"status": entity.ItemStatusNew,
	})
	if err != nil {
		return fmt.Errorf("collection.Find: %w", err)
	}
	defer cursor.Close(ctx)

	var items []entity.Item

	err = cursor.All(ctx, &items)
	if err != nil {
		return fmt.Errorf("cursor.All: %w", err)
	}

	for _, item := range items {
		var result openai.Result

		result, err = s.ai.Rate(ctx, item)
		if err != nil {
			return fmt.Errorf("ai.Rate: %w", err)
		}

		item.Status = entity.ItemStatusRated
		item.Importance = &result.Importance
		item.ShortSummary = &result.Summary

		_, err = s.collection.ReplaceOne(ctx, bson.D{
			{Key: "title", Value: item.Title},
			{Key: "published_at", Value: item.PublishedAt},
		}, item)
		if err != nil {
			return fmt.Errorf("collection.ReplaceOne: %w", err)
		}
	}

	return nil
}
