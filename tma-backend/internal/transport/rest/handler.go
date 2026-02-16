package rest

import (
	"context"
	"errors"
	"net/http"

	"tma-backend/internal/app/tgapp/config"
	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"
	authUc "tma-backend/internal/usecase/auth"
	"tma-backend/internal/usecase/payments"
	tgappUc "tma-backend/internal/usecase/tgapp"
	"tma-backend/pkg/auth"

	"fibarium/go-kit/log"

	"github.com/ogen-go/ogen/ogenerrors"
	"go.uber.org/zap"
)

var (
	errPropertyBusyMessage      = "the property is occupied by another account"
	errPropertyBoundMessage     = "the property is bound to your account"
	errPropertyConditionIgnored = "the property condition is not met"
	errPropertyUnknownMessage   = "the property is unknown"
	errPropertyDisabled         = "the property is disabled"
	errInvalidSignatureMessage  = "invalid signature"
	errExpiredSignatureMessage  = "expired signature"
	errInvalidTonWallet         = "ton wallet not installed"
	errUnauthorized             = "unauthorized"
)

type Usecases struct {
	Auth       authUc.Usecase
	TgApp      *tgappUc.Service
	PaymentSvc *payments.Service
}

type Handler struct {
	us     Usecases
	logger *log.Logger
	cfg    *config.Config
}

func (h *Handler) EventWallets(ctx context.Context) ([]rest.EventWalletsOKItem, error) {
	// return h.us.TgApp.GetTonWallets(ctx)
	return nil, nil
}

func NewHandler(us Usecases, cfg *config.Config, logger *log.Logger) *Handler {
	return &Handler{
		us:     us,
		cfg:    cfg,
		logger: logger,
	}
}

func (h *Handler) NewError(ctx context.Context, err error) *rest.DefaultErrorStatusCode {
	var securityErr *ogenerrors.SecurityError
	if errors.As(err, &securityErr) {
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errUnauthorized,
			},
			StatusCode: http.StatusUnauthorized,
		}
	}

	switch {
	default:
	case errors.Is(err, auth.ErrUnauthorized):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errUnauthorized,
			},
			StatusCode: http.StatusUnauthorized,
		}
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
	case errors.Is(err, domain.ErrPropertyTypeUnknown):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errPropertyUnknownMessage,
			},
			StatusCode: http.StatusBadRequest,
		}
	case errors.Is(err, domain.ErrPropertyTypeDisabled):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errPropertyDisabled,
			},
			StatusCode: http.StatusBadRequest,
		}
	case errors.Is(err, domain.ErrPropertyBound):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errPropertyBoundMessage,
			},
			StatusCode: http.StatusBadRequest,
		}
	case errors.Is(err, domain.ErrPropertyBusy):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errPropertyBusyMessage,
			},
			StatusCode: http.StatusBadRequest,
		}
	case errors.Is(err, domain.ErrPropertyConditionIgnored):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errPropertyConditionIgnored,
			},
			StatusCode: http.StatusBadRequest,
		}
	case errors.Is(err, domain.ErrTonWalletEmpty):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errInvalidTonWallet,
			},
			StatusCode: http.StatusBadRequest,
		}
	case errors.Is(err, domain.ErrInvalidSignature):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errInvalidSignatureMessage,
			},
			StatusCode: http.StatusBadRequest,
		}
	case errors.Is(err, domain.ErrExpiredSignature):
		return &rest.DefaultErrorStatusCode{
			Response: rest.APIErrorResponse{
				ErrorMsg: errExpiredSignatureMessage,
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
