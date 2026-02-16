package rest

import (
	"context"
	"errors"
	"fmt"

	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"
	"tma-backend/internal/usecase/tgapp"
	authPkg "tma-backend/pkg/auth"
)

func (h *Handler) BindProperty(ctx context.Context, req *rest.BindPropertyReq) error {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return authPkg.ErrUnauthorized
	}

	err := h.us.TgApp.BindProperty(ctx, tgapp.CreateBindPropertyRequest{
		UserID:     session.UserID,
		PropertyID: req.PropertyID,
		Value:      req.Value.Value,
	})
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			return domain.ErrPropertyNotFound
		}
		return err
	}

	return nil
}

func (h *Handler) GetListActivities(ctx context.Context, params rest.GetListActivitiesParams) ([]rest.Property, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	taskCategory := domain.TaskCategoryAll
	if params.Type.Value == rest.GetListActivitiesTypeTasks {
		taskCategory = domain.TaskCategoryTask
	} else if params.Type.Value == rest.GetListActivitiesTypeReferrals {
		taskCategory = domain.TaskCategoryReferralClaim
	}

	resp, err := h.us.TgApp.GetActivitiesForUser(ctx, taskCategory, session.UserID)
	if err != nil {
		return nil, err
	}

	items := make([]rest.Property, 0, len(resp))
	for i := range resp {
		item := rest.Property{
			PropertyID: resp[i].ID,
			Name:       resp[i].Name,
			Points:     rest.OptUint32{Value: uint32(resp[i].Points), Set: resp[i].Points > 0},
			TaskType:   mappingPropertyTypeToRest(resp[i].PropertyType),
			Completed:  resp[i].Completed,
			Available:  rest.OptBool{Value: resp[i].Available, Set: resp[i].Available},
		}
		if len(resp[i].LogoURLs) > 0 && resp[i].LogoURLs[0] != "" {
			item.LogoURL = fmt.Sprintf("%s/logo/%s", h.cfg.StaticFile.BaseURL, resp[i].LogoURLs[0])
		}

		if resp[i].ShortInfo != nil {
			item.ShortInfo = rest.OptString{Value: *resp[i].ShortInfo, Set: true}
		}

		if resp[i].Description != nil {
			item.Description = rest.OptString{Value: *resp[i].Description, Set: true}
		}

		if resp[i].RequiredInfo != nil {
			item.RequiredInfo = rest.OptString{Value: *resp[i].RequiredInfo, Set: true}
		}

		if resp[i].WithRedirect() {
			link := resp[i].Data.GetData().(*domain.CommunityConditionTask).Link
			item.Link = rest.OptString{Value: link, Set: true}
		}

		if resp[i].WithCountAction() {
			minCountAction := resp[i].Data.GetCounter()
			item.MinCountAction = rest.OptUint32{Value: minCountAction, Set: true}
			item.CurrentCountAction = rest.OptUint32{Value: resp[i].CurrentCountAction, Set: true}
		}

		items = append(items, item)
	}

	return items, nil
}

func mappingPropertyTypeToRest(v domain.PropertyType) rest.PropertyTaskType {
	switch v {
	case domain.PropertyTypeJoinTelegramChannel:
		return rest.PropertyTaskTypeJoinTgChannel
	case domain.PropertyTypeJoinTelegramBot:
		return rest.PropertyTaskTypeJoinTgBot
	case domain.PropertyTypeJoinTwitterChannel:
		return rest.PropertyTaskTypeJoinXChannel
	case domain.PropertyTypeLikeTwitterPost:
		return rest.PropertyTaskTypeLikeXPost
	case domain.PropertyTypeJoinFarcastChannel:
		return rest.PropertyTaskTypeJoinFarcasterChannel
	case domain.PropertyTypeTonWallet:
		return rest.PropertyTaskTypeBindTonWallet
	case domain.PropertyTypeFibariumID:
		return rest.PropertyTaskTypeBindFibariumID
	case domain.PropertyTypeClaim1Friend,
		domain.PropertyTypeClaim3Friend,
		domain.PropertyTypeClaim5Friend,
		domain.PropertyTypeClaim10Friend:
		return rest.PropertyTaskTypeClaimReferrals
	case domain.PropertyTypeTonDNS:
		return rest.PropertyTaskTypeBindTonDNS
	case domain.PropertyTypeGameSpinsAction:
		return rest.PropertyTaskTypeBindGameSpins
	case domain.PropertyTypeCountOnchainAction:
		return rest.PropertyTaskTypeBindOnchainCountAction
	case domain.PropertyTypeOnchainBalance:
		return rest.PropertyTaskTypeBindOnchainBalance
	}

	return rest.PropertyTaskTypeUnspecified
}
