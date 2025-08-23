package telegram

import (
	"fmt"
	"time"

	"github.com/celestix/telegraph-go/v2"
	telegram "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/sadpenguinn/breaking/internal/app/breaking/entity"
	"github.com/thanhpk/randstr"
)

const (
	telegraphTitle = "Дайджест"
)

type (
	Telegram interface {
		Send(c telegram.Chattable) (telegram.Message, error)
	}

	Telegraph interface {
		CreateAccount(shortName string, opts *telegraph.CreateAccountOpts) (*telegraph.Account, error)
		CreatePage(accessToken string, title string, content string, opts *telegraph.PageOpts) (*telegraph.Page, error)
	}

	Service struct {
		channelID            int64
		telegraphAccessToken string

		telegramApi  Telegram
		telegraphApi Telegraph
	}
)

func New(
	channelID int64,
	telegramApi Telegram,
	telegraphApi Telegraph,
) (*Service, error) {
	account, err := telegraphApi.CreateAccount(randstr.String(8), nil)
	if err != nil {
		return nil, fmt.Errorf("telegraphApi.CreateAccount: %w", err)
	}

	return &Service{
		channelID:            channelID,
		telegraphAccessToken: account.AccessToken,
		telegramApi:          telegramApi,
		telegraphApi:         telegraphApi,
	}, nil
}

func (s *Service) SendEmergency(item entity.Outbox) error {
	message := fmt.Sprintf(`**%s**
%s
%s`, item.Title, item.Content, item.Link)

	_, err := s.telegramApi.Send(telegram.NewMessage(s.channelID, message))
	if err != nil {
		return fmt.Errorf("telegramApi.Send: %w", err)
	}

	return nil
}

func (s *Service) SendDigest(items []entity.Outbox) error {
	var content string

	for i, item := range items {
		if i > 0 {
			content += "\n"
		}

		content += fmt.Sprintf(`<h5><a href="%s">%s</a></h5>
%s
`, item.Link, item.Title, item.Content)
	}

	now := time.Now()
	title := fmt.Sprintf("%s %d/%d/%d", telegraphTitle, now.Year(), now.Month(), now.Day())

	page, err := s.telegraphApi.CreatePage(s.telegraphAccessToken, title, content, nil)
	if err != nil {
		return fmt.Errorf("telegraphApi.CreatePage: %w", err)
	}

	_, err = s.telegramApi.Send(telegram.NewMessage(s.channelID, page.Url))
	if err != nil {
		return fmt.Errorf("telegramApi.Send: %w", err)
	}

	return nil
}
