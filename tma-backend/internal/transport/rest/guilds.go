package rest

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"
	authPkg "tma-backend/pkg/auth"

	"fibarium/go-kit/utils"
)

func (h *Handler) GetGuildByExternalID(ctx context.Context, params rest.GetGuildByExternalIDParams) (*rest.Guild, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	resp, err := h.us.TgApp.GetGuildByExternalID(ctx, session.UserID, params.GuildID)
	if err != nil {
		if errors.Is(err, domain.ErrEntityNotFound) {
			return nil, domain.ErrGuildNotFound
		}
		return nil, err
	}

	return utils.Ptr(mappingGuildToRest(h.cfg.StaticFile.BaseURL, resp)), nil
}

func (h *Handler) GetGuildList(ctx context.Context) ([]rest.Guild, error) {
	session := authPkg.GetSessionUser(ctx)
	if session == nil {
		return nil, authPkg.ErrUnauthorized
	}

	items, err := h.us.TgApp.GetGuildList(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	var resp []rest.Guild
	for i := range items {
		resp = append(resp, mappingGuildToRest(h.cfg.StaticFile.BaseURL, items[i]))
	}

	return resp, nil
}

func mappingGuildToRest(staticBaseURL string, v domain.GuildForUser) rest.Guild {
	resp := rest.Guild{
		Name:         v.Name,
		ID:           rest.GuildID(v.ID),
		AccessStatus: mappingGuildAccessStatus(v.GuildAccessStatus),
		CountUsers:   v.CountUsers,
		PhotoUsers:   v.PhotoUsers,
		Points:       uint32(v.Points),
		Score:        1,
		Members:      mappingGuildMemberToRestArray(v.Members),
	}

	if v.LogoURL != nil {
		if strings.HasPrefix(*v.LogoURL, "https://") {
			resp.LogoURL = *v.LogoURL
		} else {
			resp.LogoURL = fmt.Sprintf("%s/guilds/%s", staticBaseURL, *v.LogoURL)
		}
	}

	if v.ShortInfo != nil {
		resp.ShortInfo = rest.OptString{Value: *v.ShortInfo, Set: true}
	}

	if v.Description != nil {
		resp.Description = rest.OptString{Value: *v.Description, Set: true}
	}

	if v.InviteLink != nil {
		resp.Link = rest.OptString{Value: *v.InviteLink, Set: true}
	}

	return resp
}

func mappingGuildAccessStatus(accessStatus domain.GuildAccessStatus) rest.GuildAccessStatus {
	switch accessStatus {
	case domain.GuildAccessStatusReady:
		return rest.GuildAccessStatusReady
	case domain.GuildAccessStatusAccepted:
		return rest.GuildAccessStatusAccepted
	case domain.GuildAccessStatusForbidden:
		return rest.GuildAccessStatusForbidden
	}

	return rest.GuildAccessStatusUnspecified
}

func mappingGuildMemberToRest(m domain.GuildMember) rest.GuildMember {
	return rest.GuildMember{
		Username: m.Username,
		Points:   uint32(m.Points),
		LogoURL:  rest.OptString{Value: m.LogoURL, Set: m.LogoURL != ""},
	}
}

func mappingGuildMemberToRestArray(members []domain.GuildMember) []rest.GuildMember {
	items := make([]rest.GuildMember, len(members))
	for i := range members {
		items[i] = mappingGuildMemberToRest(members[i])
	}

	return items
}
