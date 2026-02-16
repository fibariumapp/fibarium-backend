package auth

import (
	"context"
	"encoding/base64"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/generate"

	"fibarium/go-kit/constants"
	v1 "fibarium/go-kit/events/v1"
	"fibarium/go-kit/utils"

	"github.com/pkg/errors"
	initdata "github.com/telegram-mini-apps/init-data-golang"
	"go.uber.org/zap"
)

var ErrInvalidTelegramData = errors.New("invalid telegram data")

// CreateLogin Validates initData from the Telegram Mini App.
// You can find more info here: https://core.telegram.org/bots/webapps#validating-data-received-via-the-mini-app.
// Args:
// bot_token: The token you received (will receive) when creating a bot in BotFather.
// auth_data: Chain of all received fields, sorted alphabetically, in the format key=<value>
// with a line feed character ('\\n', 0x0A) used as separator -
// e.g., 'auth_date=<auth_date>\\nquery_id=<query_id>\\nuser=<user>'.
// Returns:
// True if the provided auth_data valid, False otherwise.
func (s *Service) CreateLogin(ctx context.Context, payload string) (domain.UserAuth, error) {
	rawBytes, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return domain.UserAuth{}, err
	}

	var expiredAt time.Duration
	if s.cfg.Environment == "" || s.cfg.Environment == constants.ServiceEnvironmentLocal {
		s.logger.Info("auth payload for TMA auth", zap.String("payload", payload))
		expiredAt = 100000 * time.Hour //nolint:mnd
	} else if s.cfg.Environment == constants.ServiceEnvironmentDev {
		expiredAt = 10000 * time.Hour //nolint:mnd
	} else if s.cfg.Environment == constants.ServiceEnvironmentProd {
		expiredAt = sessionTTL
	}
	err = initdata.Validate(utils.Bytes2String(rawBytes), s.cfg.BotToken, expiredAt)
	switch {
	default:
		return domain.UserAuth{}, domain.ErrInvalidSignature
	case errors.Is(err, initdata.ErrAuthDateMissing):
	case errors.Is(err, initdata.ErrExpired):
		return domain.UserAuth{}, domain.ErrExpiredSignature
	case err == nil:
	}

	data, err := initdata.Parse(utils.Bytes2String(rawBytes))
	if err != nil {
		return domain.UserAuth{}, ErrInvalidTelegramData
	}

	// check that user not bound to web3 dapp
	user, err := s.repo.GetTelegramUserByTelegramID(ctx, domain.TelegramID(data.User.ID))
	switch {
	default:
		return domain.UserAuth{}, err
	case errors.Is(err, domain.ErrEntityNotFound):
		var gifts []domain.TelegramUserGift
		welcomeTask, _ := s.repo.GetPropertyByType(ctx, domain.PropertyTypeTelegramWelcome)
		if welcomeTask.ID > 0 {
			gifts = append(gifts, domain.TelegramUserGift{ID: welcomeTask.ID, IsOneTime: welcomeTask.IsOneTime, Points: welcomeTask.Points})
		}

		var premiumTask domain.Task
		if data.User.IsPremium {
			premiumTask, _ = s.repo.GetPropertyByType(ctx, domain.PropertyTypeTelegramPremium)
			if premiumTask.ID > 0 {
				gifts = append(gifts, domain.TelegramUserGift{
					ID:        premiumTask.ID,
					IsOneTime: premiumTask.IsOneTime,
					Points:    premiumTask.Points,
				})
			}
		}

		gmTask, _ := s.repo.GetPropertyByType(ctx, domain.PropertyTypeGM)
		if gmTask.ID > 0 {
			gifts = append(gifts, domain.TelegramUserGift{ID: gmTask.ID, IsOneTime: gmTask.IsOneTime, Points: gmTask.Points})
		}

		createTgUserReq := domain.CreateTelegramUserRequest{
			TelegramID:   domain.TelegramID(data.User.ID),
			FirstName:    data.User.FirstName,
			UserName:     data.User.Username,
			UserLanguage: domain.UserLanguage(data.User.LanguageCode),
			IsPremium:    data.User.IsPremium,
			PhotoURL:     data.User.PhotoURL,
			ReferralCode: generate.Code(generate.ReferralCodeLength),
			Gifts:        gifts,
			IsTMA:        true,
		}

		newUserID, err := s.repo.CreateTelegramUser(ctx, createTgUserReq)
		if err != nil {
			return domain.UserAuth{}, err
		}

		if data.StartParam != "" {
			err = s.publisherSvc.ReferralsInvitedCreateSend(ctx, &v1.ReferralUserInvited{
				Username:     createTgUserReq.GetUsername(),
				ReferralCode: data.StartParam,
				UserId:       uint64(newUserID),
				IsPremium:    createTgUserReq.IsPremium,
			})
			if err != nil {
				s.logger.Info("publisherSvc: create invited reward failed", zap.Error(err))
			}
		}

		return domain.UserAuth{
			TelegramID:        data.User.ID,
			ID:                newUserID,
			IsWelcome:         welcomeTask.ID > 0,
			WelcomePoints:     welcomeTask.Points,
			IsTelegramPremium: data.User.IsPremium,
			PremiumPoints:     premiumTask.Points,
			IsGM:              gmTask.ID > 0,
			GmPoints:          gmTask.Points,
		}, nil
	case err == nil:
	}

	if user.Status == domain.UserStatusBanned {
		return domain.UserAuth{}, domain.ErrUserIsBanned
	}

	updateUserRequest := v1.UserProfileUpdateEvent{
		Identifier: &v1.UserProfileUpdateEvent_UserID{UserID: int64(user.ID)},
	}

	var needUpdate bool
	if user.ProfileURL != data.User.PhotoURL {
		needUpdate = true
		updateUserRequest.ProfileURL = &data.User.PhotoURL
	}

	if user.UserName != data.User.Username {
		needUpdate = true
		updateUserRequest.Username = &data.User.Username
	}

	if user.FirstName != data.User.FirstName {
		needUpdate = true
		updateUserRequest.FirstName = &data.User.FirstName
	}

	var welcomeTask domain.BindTask
	if user.IsTMA == false { // welcome points for first launch
		needUpdate = true
		updateUserRequest.IsTMA = utils.Ptr(true)
		welcomeTask, _ = s.repo.CreateTaskForUser(ctx, domain.PropertyTypeTelegramWelcome, user.ID)
	}

	if user.Status != domain.UserStatusActive {
		needUpdate = true
		updateUserRequest.UserStatus = utils.Ptr(v1.UserStatus_UserStatusActive)
	}

	if needUpdate {
		err = s.publisherSvc.UsersProfileUpdateSend(ctx, &updateUserRequest)
		if err != nil {
			s.logger.Error("publisherSvc: failed to update user info", zap.Error(err))
		}
	}

	dailyTask, _ := s.repo.CreateDailyTaskForUser(ctx, domain.PropertyTypeGM, user.ID)
	return domain.UserAuth{
		TelegramID:    data.User.ID,
		ID:            user.ID,
		IsGM:          dailyTask.ID > 0,
		GmPoints:      dailyTask.Points,
		IsWelcome:     welcomeTask.ID > 0,
		WelcomePoints: welcomeTask.Points,
	}, nil
}
