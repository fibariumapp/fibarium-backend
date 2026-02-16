package rest

import (
	"context"
	"errors"
	"fmt"

	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"
	authPkg "tma-backend/pkg/auth"
)

func (h *Handler) TgUserProfile(ctx context.Context, req *rest.TgUserProfileReq) error {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return authPkg.ErrUnauthorized
	}

	updateUserInfoRequest := domain.UpdateUserInfoRequest{
		UserID: session.UserID,
	}
	if req.ProfileURL.Set {
		updateUserInfoRequest.ProfileURL = &req.ProfileURL.Value
	}

	err := h.us.TgApp.UpdateUserProfile(ctx, updateUserInfoRequest)
	if err != nil {
		return err
	}

	return nil
}

func (h *Handler) TgGetUser(ctx context.Context) (*rest.TgGetUserOK, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	user, err := h.us.TgApp.GetTelegramUser(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	return &rest.TgGetUserOK{
		Username:              user.UserName,
		Picture:               user.ProfileURL,
		ReferralLink:          user.ReferralCode,
		Points:                uint32(user.BalancePoints),
		IsFibarium:            user.IsWeb,
		UnclaimedAchievements: mappingAchievementToRestArray(h.cfg.StaticFile.BaseURL, user.UnclaimedAchievements),
	}, nil
}

func (h *Handler) TgCreateAuthUser(ctx context.Context, req *rest.TgCreateAuthUserReq) (*rest.TgCreateAuthUserOK, error) {
	user, err := h.us.Auth.CreateLogin(ctx, req.Payload)
	if err != nil {
		return nil, err
	}

	token, err := h.us.Auth.CreateTelegramMiniAppToken(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &rest.TgCreateAuthUserOK{
		AccessToken: token,
		Gift: rest.AuthGift{
			IsGm:          rest.OptBool{Value: user.IsGM, Set: user.IsGM},
			GmPoints:      rest.OptUint32{Value: uint32(user.GmPoints), Set: user.IsGM},
			IsPremium:     rest.OptBool{Value: user.IsTelegramPremium, Set: user.IsTelegramPremium},
			PremiumPoints: rest.OptUint32{Value: uint32(user.PremiumPoints), Set: user.IsTelegramPremium},
			IsWelcome:     rest.OptBool{Value: user.IsWelcome, Set: user.IsWelcome},
			WelcomePoints: rest.OptUint32{Value: uint32(user.WelcomePoints), Set: user.IsWelcome},
		},
	}, nil
}

func (h *Handler) UserAchievementClaim(ctx context.Context, params rest.UserAchievementClaimParams) error {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return authPkg.ErrUnauthorized
	}

	err := h.us.TgApp.UpdateAchievementClaimed(ctx, session.UserID, domain.AchievementType(params.AchType))
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			return domain.ErrAchievementNotFound
		}
		return err
	}

	return nil
}

func (h *Handler) GetUserAchievements(ctx context.Context) ([]rest.Achievement, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	resp, err := h.us.TgApp.GetUserAchievementList(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	return mappingAchievementToRestArray(h.cfg.StaticFile.BaseURL, resp), nil
}

func mappingAchievementToRest(staticBaseURL string, v domain.Achievement) rest.Achievement {
	resp := rest.Achievement{
		AchType:   uint32(v.AchievementType),
		Name:      v.Name,
		Points:    uint32(v.Points),
		IsClaimed: v.IsClaimed,
	}

	if v.Description != nil {
		resp.Description = *v.Description
	}

	if v.LogoURL != "" {
		resp.LogoURL = fmt.Sprintf("%s/badges/%s", staticBaseURL, v.LogoURL)
	}

	return resp
}

func mappingAchievementToRestArray(staticBaseURL string, members []domain.Achievement) []rest.Achievement {
	items := make([]rest.Achievement, len(members))
	for i := range members {
		items[i] = mappingAchievementToRest(staticBaseURL, members[i])
	}

	return items
}
