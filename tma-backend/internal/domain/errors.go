package domain

import "github.com/pkg/errors"

var (
	ErrEntityNotFound               = errors.New("entity not found")
	ErrEntityDuplicate              = errors.New("entity duplicate")
	ErrInvalidSignature             = errors.New("invalid signature")
	ErrExpiredSignature             = errors.New("expired signature")
	ErrPropertyTypeUnknown          = errors.New("property type is unknown")
	ErrTypeAssertionFailed          = errors.New("type assertion to []byte failed")
	ErrPropertyBusy                 = errors.New("property busy by another user")
	ErrPropertyBound                = errors.New("property bound")
	ErrPropertyConditionIgnored     = errors.New("property condition is not met")
	ErrPropertyTemporaryInvalid     = errors.New("property temporary invalid")
	ErrTonWalletEmpty               = errors.New("ton wallet empty")
	ErrInvalidTaskPoints            = errors.New("invalid task points")
	ErrPropertyTypeDisabled         = errors.New("property type is disabled")
	ErrGuildStatusDisabled          = errors.New("guild status is disabled")
	ErrUserIsBanned                 = errors.New("user is banned")
	ErrExternalServiceRateLimit     = errors.New("external service rate limit")
	ErrAchievementAlreadyClaimed    = errors.New("achievement already claimed")
	ErrPropertyNotFound             = errors.New("property not found")
	ErrGuildNotFound                = errors.New("guild not found")
	ErrAchievementNotFound          = errors.New("achievement not found")
	ErrAchievementUnavailable       = errors.New("achievement unavailable")
	ErrBoosterStartCompletedInvalid = errors.New("booster startAt >= completedAt invalid")
)
