package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/shared"
	"github.com/sadpenguinn/breaking/internal/app/breaking/entity"
)

const (
	model = "gpt-4.1"
)

type (
	Service struct {
		api openai.ChatCompletionService
	}
)

func New(
	api openai.ChatCompletionService,
) *Service {
	return &Service{
		api: api,
	}
}

type (
	Result struct {
		Summary    string `json:"summary"`
		Importance int64  `json:"importance"`
	}
)

func (s *Service) Rate(ctx context.Context, item entity.Item) (Result, error) {
	input, err := json.Marshal(item)
	if err != nil {
		return Result{}, fmt.Errorf("json.Marshal: %w", err)
	}

	res, err := s.api.New(ctx, openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			{
				OfDeveloper: &openai.ChatCompletionDeveloperMessageParam{
					Content: openai.ChatCompletionDeveloperMessageParamContentUnion{
						OfString: openai.Opt(instruction),
					},
				},
			},
			{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.Opt(string(input)),
					},
				},
			},
		},
		Model: model,
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONSchema: &shared.ResponseFormatJSONSchemaParam{
				JSONSchema: openai.ResponseFormatJSONSchemaJSONSchemaParam{
					Name:   "rate",
					Schema: schema(),
				},
			},
		},
	})
	if err != nil {
		return Result{}, fmt.Errorf("openai.New: %w", err)
	}

	if len(res.Choices) == 0 {
		return Result{}, errors.New("no choices found")
	}

	choice := res.Choices[0]

	var result Result
	err = json.Unmarshal([]byte(choice.Message.Content), &result)
	if err != nil {
		return Result{}, fmt.Errorf("json.Unmarshal: %w", err)
	}

	return result, nil
}

func schema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"importance": map[string]interface{}{
				"type": "integer",
			},
			"summary": map[string]interface{}{
				"type": "string",
			},
		},
		"required": []string{"name", "summary"},
	}
}
