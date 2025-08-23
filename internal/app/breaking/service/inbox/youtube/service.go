package youtube

import (
	"errors"
	"fmt"
	"time"

	"github.com/sadpenguinn/breaking/internal/app/breaking/entity"
	"google.golang.org/api/youtube/v3"
)

var (
	maxVideosByChannel int64 = 10
	timeLayout               = "2006-01-02T15:04:05Z"
)

type (
	Service struct {
		subscriptions []string

		api *youtube.Service
	}
)

func New(
	subscriptions []string,
	api *youtube.Service,
) *Service {
	return &Service{
		subscriptions: subscriptions,
		api:           api,
	}
}

func (s *Service) ReadAll() ([]entity.Inbox, error) {
	inboxItems := make([]entity.Inbox, 0, 50)

	for _, subscription := range s.subscriptions {
		feed, err := s.readOne(subscription)
		if err != nil {
			return nil, fmt.Errorf("readOne: %w", err)
		}

		for _, item := range feed {
			var published time.Time

			published, err = time.Parse(timeLayout, item.Snippet.PublishedAt)
			if err != nil {
				return nil, fmt.Errorf("time.Parse(%s): %w", item.Snippet.PublishedAt, err)
			}

			inboxItems = append(inboxItems, entity.Inbox{
				Link:        fmt.Sprintf("https://www.youtube.com/watch?v=%s", item.Snippet.ResourceId.VideoId),
				Title:       item.Snippet.Title,
				PublishedAt: published,
			})
		}
	}

	return inboxItems, nil
}

func (s *Service) readOne(channelID string) ([]*youtube.PlaylistItem, error) {
	channelsCall := s.api.Channels.List([]string{"contentDetails"}).Id(channelID)
	channelsResponse, err := channelsCall.Do()
	if err != nil {
		return nil, fmt.Errorf("api.Channels.List: %w", err)
	}

	if len(channelsResponse.Items) == 0 {
		return nil, errors.New("channel not found")
	}

	uploadsPlaylistID := channelsResponse.Items[0].ContentDetails.RelatedPlaylists.Uploads

	playlistCall := s.api.PlaylistItems.List([]string{"snippet"}).
		PlaylistId(uploadsPlaylistID).
		MaxResults(maxVideosByChannel)

	playlistResponse, err := playlistCall.Do()
	if err != nil {
		return nil, fmt.Errorf("api.PlaylistItems.List: %w", err)
	}

	return playlistResponse.Items, nil
}
