package tgbot_chats

import (
	"context"
	"fmt"
	"runtime"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"go.uber.org/zap"
)

func (s *Service) defaultMiddlewares() []bot.Middleware {
	return []bot.Middleware{
		// s.skipOtherTypesMiddleware,
		s.panicRecoveryMiddleware,
	}
}

func (s *Service) skipOtherTypesMiddleware(next bot.HandlerFunc) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.Message == nil && (update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil) {
			s.logger.Info("skipOtherTypesMiddleware: update is not message or callback query.", zap.Any("update", update))
			return
		}

		next(ctx, b, update)
	}
}

func (s *Service) panicRecoveryMiddleware(next bot.HandlerFunc) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		defer func() {
			if err := recover(); err != nil {
				stackSize := 4 * 1024 // 4KB
				stack := make([]byte, stackSize)
				length := runtime.Stack(stack, true)
				stack = stack[:length]

				if ctx.Err() != nil {
					return
				}

				s.logger.Error(fmt.Sprintf("[PANIC RECOVER] %v %s\n", err, stack))
			}
		}()

		next(ctx, b, update)
	}
}
