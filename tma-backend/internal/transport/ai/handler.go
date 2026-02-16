package rest

import (
	"context"
	"errors"
	"net/http"

	"tma-backend/internal/app/tgbot_chats/config"
	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest-ai/v1"
	"tma-backend/internal/usecase/ai"

	"fibarium/go-kit/log"

	"go.uber.org/zap"
)

type Usecases struct {
	AI *ai.Service
}

type Handler struct {
	us     Usecases
	logger *log.Logger
	cfg    *config.Config
}

func (h *Handler) GetGuildList(ctx context.Context) ([]rest.Guild, error) {
	// TODO implement me
	panic("implement me")
}

func NewHandler(us Usecases, cfg *config.Config, logger *log.Logger) *Handler {
	return &Handler{
		us:     us,
		cfg:    cfg,
		logger: logger,
	}
}

func (h *Handler) NewError(ctx context.Context, err error) *rest.DefaultErrorStatusCode {
	switch {
	default:
	case errors.Is(err, domain.ErrUserIsBanned):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: "user is banned",
			},
			StatusCode: http.StatusUnauthorized,
		}
	case errors.Is(err, domain.ErrEntityNotFound),
		errors.Is(err, domain.ErrGuildNotFound),
		errors.Is(err, domain.ErrPropertyNotFound),
		errors.Is(err, domain.ErrAchievementNotFound):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: err.Error(),
			},
			StatusCode: http.StatusNotFound,
		}
	case errors.Is(err, domain.ErrAchievementAlreadyClaimed):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: err.Error(),
			},
			StatusCode: http.StatusBadRequest,
		}
	case errors.Is(err, domain.ErrAchievementUnavailable):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: err.Error(),
			},
			StatusCode: http.StatusBadRequest,
		}
	case err == nil:
	}

	log.Ctx(ctx).Error("handler.NewError", zap.Error(err))
	return &rest.DefaultErrorStatusCode{
		Response: rest.APIErrorResponse{
			ErrorMsg: "internal server error",
		},
		StatusCode: http.StatusInternalServerError,
	}
}

func (h *Handler) HealthCheck(_ context.Context) (*rest.HealthCheckOK, error) {
	return &rest.HealthCheckOK{Status: "server ready"}, nil
}
