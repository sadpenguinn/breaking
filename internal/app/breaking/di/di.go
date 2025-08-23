package di

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/MatusOllah/slogcolor"
	"github.com/celestix/telegraph-go/v2"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	openaiApi "github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
	"github.com/robfig/cron/v3"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/ai/openai"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/inbox/rss"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/inbox/youtube"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/outbox/telegram"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/processor/deduple"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/processor/digest"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/processor/important"
	"github.com/sadpenguinn/breaking/internal/app/breaking/service/processor/rate"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	youtubeOption "google.golang.org/api/option"
	youtubeApi "google.golang.org/api/youtube/v3"
)

type (
	Lifecycle struct {
		Starter func(ctx context.Context) error
		Stopper func(ctx context.Context) error
	}
)

func Resolve(ctx context.Context) (*Lifecycle, error) {
	slog.SetDefault(slog.New(slogcolor.NewHandler(os.Stdout, slogcolor.DefaultOptions)))

	err := configure()
	if err != nil {
		return nil, fmt.Errorf("configure: %w", err)
	}

	rssSubscriptions := viper.GetStringSlice("subscription.rss")
	youtubeSubscriptions := viper.GetStringSlice("subscription.youtube")

	db, err := mongo.Connect(ctx, options.Client().ApplyURI(viper.GetString("mongo.uri")))
	if err != nil {
		return nil, fmt.Errorf("mongo.Connect: %w", err)
	}

	collection := db.Database("breaking").Collection("feed")

	openaiRemoteApi := openaiApi.NewChatCompletionService(
		option.WithBaseURL(viper.GetString("openai.url")),
		option.WithAPIKey(viper.GetString("openai.access_key")),
	)

	youtubeRemoteApi, err := youtubeApi.NewService(
		ctx,
		youtubeOption.WithAPIKey(viper.GetString("youtube.access_key")),
	)
	if err != nil {
		return nil, fmt.Errorf("youtubeApi.NewService: %w", err)
	}

	telegramRemoteApi, err := tgbotapi.NewBotAPI(viper.GetString("telegram.bot_token"))
	if err != nil {
		return nil, fmt.Errorf("tgbotapi.NewBotAPI: %w", err)
	}

	telegraphRemoteApi := telegraph.GetTelegraphClient(nil)

	rssInbox := rss.New(rssSubscriptions)
	youtubeInbox := youtube.New(youtubeSubscriptions, youtubeRemoteApi)

	telegramService, err := telegram.New(
		viper.GetInt64("telegram.channel_id"),
		telegramRemoteApi,
		telegraphRemoteApi,
	)
	if err != nil {
		return nil, fmt.Errorf("telegram.New: %w", err)
	}

	dedupleService := deduple.New(collection)
	rateService := rate.New(collection, openai.New(openaiRemoteApi))
	importantService := important.New(collection)
	digestService := digest.New(collection)

	scheduler := cron.New()

	_, err = scheduler.AddFunc("@every 5m", func() {
		rssFeed, schedulerErr := rssInbox.ReadAll(ctx)
		if schedulerErr != nil {
			slog.Error("rssInbox.ReadAll:", schedulerErr)
			return
		}

		youtubeFeed, schedulerErr := youtubeInbox.ReadAll()
		if schedulerErr != nil {
			slog.Error("youtubeInbox.ReadAll:", schedulerErr)
			return
		}

		feed := append(rssFeed, youtubeFeed...)

		schedulerErr = dedupleService.Do(ctx, feed)
		if schedulerErr != nil {
			slog.Error("dedupleService.Do:", schedulerErr)
			return
		}

		schedulerErr = rateService.Do(ctx)
		if schedulerErr != nil {
			slog.Error("rateService.Do:", schedulerErr)
			return
		}

		outbox, schedulerErr := importantService.Do(ctx)
		if schedulerErr != nil {
			slog.Error("importantService.Do:", schedulerErr)
			return
		}

		for _, out := range outbox {
			schedulerErr = telegramService.SendEmergency(out)
			if schedulerErr != nil {
				slog.Error("telegramService.SendEmergency:", schedulerErr)
				return
			}
		}

		slog.Info("task(main) finished")
	})
	if err != nil {
		return nil, fmt.Errorf("cron.AddFunc(main): %w", err)
	}

	_, err = scheduler.AddFunc("0 19 * * *", func() {
		outbox, schedulerErr := digestService.Do(ctx)
		if schedulerErr != nil {
			slog.Error("digestService.Do:", schedulerErr)
			return
		}

		schedulerErr = telegramService.SendDigest(outbox)
		if schedulerErr != nil {
			slog.Error("telegramService.SendDigest:", schedulerErr)
			return
		}

		slog.Info("task(digest) finished")
	})
	if err != nil {
		return nil, fmt.Errorf("cron.AddFunc(digest): %w", err)
	}

	return &Lifecycle{
		Starter: func(_ context.Context) error {
			scheduler.Start()

			slog.Info("breaking started")

			return nil
		},
		Stopper: func(ctx context.Context) error {
			scheduler.Stop()

			stopErr := db.Disconnect(ctx)
			if stopErr != nil {
				return fmt.Errorf("db.Disconnect: %w", stopErr)
			}

			slog.Info("breaking stopped")

			return nil
		},
	}, nil
}

func configure() error {
	viper.SetConfigName("config")
	viper.AddConfigPath("deployments")

	err := viper.ReadInConfig()
	if err != nil {
		return fmt.Errorf("viper.ReadInConfig: %w", err)
	}

	return nil
}
