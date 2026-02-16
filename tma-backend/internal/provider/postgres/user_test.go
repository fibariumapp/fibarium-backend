package postgres_test

import (
	"context"
	"math/rand/v2"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/pkg/constants"

	"fibarium/go-kit/utils"

	"github.com/google/uuid"
)

func createTelegramUserRequest() domain.CreateTelegramUserRequest {
	return domain.CreateTelegramUserRequest{
		FirstName:      uuid.NewString(),
		UserName:       uuid.NewString(),
		UserLanguage:   domain.UserLanguage(uuid.NewString()),
		ReferralCode:   uuid.NewString(),
		PhotoURL:       uuid.NewString(),
		Gifts:          nil,
		TelegramID:     domain.TelegramID(rand.Int64()),
		GameSpinsCount: domain.GameSpinsCount(rand.Uint32()),
		IsPremium:      true,
	}
}

func createUserPrivileges(userID domain.UserID) domain.UserPrivilege {
	return domain.UserPrivilege{
		UserID:                userID,
		PointerBoost:          rand.Uint32N(1000),
		MinWithdrawalUSD:      rand.Uint32N(1000),
		HasWithdrawalPriority: true,
		MaxTonWallets:         rand.Uint32N(1000),
	}
}

func (s *TestSuite) TestCreateTelegramUser() {
	s.Run("successful create user without referral and gifts", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10000*time.Second)
		defer cancel()

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)
	})

	s.Run("successful create user with referral", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		createInviterReq := createTelegramUserRequest()
		inviterUserID, err := s.repo.CreateTelegramUser(ctx, createInviterReq)
		s.NoError(err)
		s.True(inviterUserID > 0)

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		err = s.repo.CreateReferralTelegramUser(ctx, userID, []domain.InvitedByUser{
			{
				ID:           inviterUserID,
				TelegramID:   createInviterReq.TelegramID,
				UserStatus:   domain.UserStatusActive,
				InviteBonus:  float64(rand.UintN(1000) + 1),
				CurrencyType: domain.CurrencyTypePoints,
			},
		})
		s.NoError(err)

		var inviterID, invitedID uint32
		err = s.repo.GetConnection().QueryRow(ctx, `select inviter_level_1_id, invited_user_id from referral_users where invited_user_id = $1`, userID).Scan(&inviterID, &invitedID)
		s.NoError(err)
		s.Equal(inviterID, uint32(inviterUserID))
		s.Equal(invitedID, uint32(userID))
	})
}

func (s *TestSuite) TestCreateReferralTelegramUser() {
	s.Run("successful create user with level3", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		var referrals []domain.InvitedByUser
		for i := 0; i < constants.MaxReferralsDepth; i++ {
			createInviterReq := createTelegramUserRequest()
			inviterUserID, err := s.repo.CreateTelegramUser(ctx, createInviterReq)
			s.NoError(err)
			s.True(inviterUserID > 0)

			referrals = append(referrals, domain.InvitedByUser{
				ID:           inviterUserID,
				TelegramID:   createInviterReq.TelegramID,
				UserStatus:   domain.UserStatusActive,
				InviteBonus:  float64(rand.UintN(1000) + 1),
				CurrencyType: domain.CurrencyTypePoints,
			})

		}

		err = s.repo.CreateReferralTelegramUser(ctx, userID, referrals)
		s.NoError(err)

		const query = `
			select 
				inviter_level_1_id, inviter_level_2_id,
				inviter_level_3_id, invited_user_id
			from referral_users where invited_user_id = $1`
		var inviter1ID, inviter2ID, inviter3ID, invitedID domain.UserID
		err = s.repo.GetConnection().QueryRow(ctx, query, userID).Scan(&inviter1ID, &inviter2ID, &inviter3ID, &invitedID)
		s.NoError(err)
		s.Equal(inviter1ID, referrals[0].ID)
		s.Equal(inviter2ID, referrals[1].ID)
		s.Equal(inviter3ID, referrals[2].ID)
		s.Equal(invitedID, userID)
	})
}

func (s *TestSuite) TestGetTelegramUserByID() {
	s.Run("successful get user by ID", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		user, err := s.repo.GetTelegramUserByID(ctx, userID)
		s.NoError(err)

		s.Equal(req.FirstName, user.FirstName)
		s.Equal(req.UserName, user.UserName)
		s.Equal(req.UserLanguage, user.UserLanguage)
		s.Equal(req.ReferralCode, user.ReferralCode)
		s.Equal(req.PhotoURL, user.ProfileURL)
		s.Equal(req.TelegramID, user.TelegramID)
		s.Equal(domain.UserStatusActive, user.Status)
		s.Equal(domain.Points(0), user.BalancePoints)
		s.Equal(domain.Points(0), user.TotalPoints)
		s.Nil(user.InvitedBy)
	})

	s.Run("successful get user by ID with referral", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		createInviterReq := createTelegramUserRequest()
		inviterUserID, err := s.repo.CreateTelegramUser(ctx, createInviterReq)
		s.NoError(err)
		s.True(inviterUserID > 0)

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		err = s.repo.CreateReferralTelegramUser(ctx, userID, []domain.InvitedByUser{
			{
				ID:           inviterUserID,
				TelegramID:   createInviterReq.TelegramID,
				UserStatus:   domain.UserStatusActive,
				InviteBonus:  float64(rand.UintN(1000) + 1),
				CurrencyType: domain.CurrencyTypePoints,
			},
		})
		s.NoError(err)

		user, err := s.repo.GetTelegramUserByID(ctx, userID)
		s.NoError(err)

		s.Equal(req.FirstName, user.FirstName)
		s.Equal(req.UserName, user.UserName)
		s.Equal(req.UserLanguage, user.UserLanguage)
		s.Equal(req.ReferralCode, user.ReferralCode)
		s.Equal(req.PhotoURL, user.ProfileURL)
		s.Equal(req.TelegramID, user.TelegramID)
		s.Equal(domain.UserStatusActive, user.Status)
		s.Equal(domain.Points(0), user.BalancePoints)
		s.Equal(domain.Points(0), user.TotalPoints)
		s.Equal(inviterUserID, *user.InvitedBy)
	})

	s.Run("successful get user with privileges", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.True(userID > 0)

		userPrivileges := createUserPrivileges(userID)
		_, err = s.pgPool.Exec(ctx, `
	insert into user_privileges(user_id, pointer_boost, min_withdrawal_usd, has_withdrawal_priority, max_ton_wallets)
	values ($1, $2, $3, $4, $5)`,
			userID, userPrivileges.PointerBoost, userPrivileges.MinWithdrawalUSD,
			userPrivileges.HasWithdrawalPriority, userPrivileges.MaxTonWallets,
		)
		s.NoError(err)

		user, err := s.repo.GetTelegramUserByID(ctx, userID)
		s.NoError(err)

		s.Equal(req.FirstName, user.FirstName)
		s.Equal(req.UserName, user.UserName)
		s.Equal(req.UserLanguage, user.UserLanguage)
		s.Equal(req.ReferralCode, user.ReferralCode)
		s.Equal(req.PhotoURL, user.ProfileURL)
		s.Equal(req.TelegramID, user.TelegramID)
		s.Equal(domain.UserStatusActive, user.Status)
		s.Equal(domain.Points(0), user.BalancePoints)
		s.Equal(domain.Points(0), user.TotalPoints)
		s.Equal(userPrivileges.UserID, user.UserPrivilege.UserID)
		s.Equal(userPrivileges.PointerBoost, user.UserPrivilege.PointerBoost)
		s.Equal(userPrivileges.MinWithdrawalUSD, user.UserPrivilege.MinWithdrawalUSD)
		s.Equal(userPrivileges.HasWithdrawalPriority, user.UserPrivilege.HasWithdrawalPriority)
		s.Equal(userPrivileges.MaxTonWallets, user.UserPrivilege.MaxTonWallets)
		s.Nil(user.InvitedBy)
	})
}

func (s *TestSuite) TestGetTelegramUserByTelegramID() {
	s.Run("successful get user by telegramID", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		user, err := s.repo.GetTelegramUserByTelegramID(ctx, req.TelegramID)
		s.NoError(err)

		s.Equal(userID, user.ID)
		s.Equal(domain.Points(0), user.BalancePoints)
		s.Equal(req.ReferralCode, user.ReferralCode)
		s.Equal(domain.UserStatusActive, user.Status)
	})
}

func (s *TestSuite) TestUpdateUserInfo() {
	s.Run("successful update user info by userID", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		updateReq := domain.UpdateUserInfoRequest{
			ProfileURL: utils.Ptr(uuid.NewString()),
			Username:   utils.Ptr(uuid.NewString()),
			FirstName:  utils.Ptr(uuid.NewString()),
			IsTMA:      utils.Ptr(!req.IsTMA),
			UserID:     userID,
			UserStatus: domain.UserStatusDeactivated,
		}
		err = s.repo.UpdateUserInfo(ctx, updateReq)
		s.NoError(err)

		user, err := s.repo.GetTelegramUserByID(ctx, userID)
		s.NoError(err)

		s.Equal(*updateReq.ProfileURL, user.ProfileURL)
		s.Equal(*updateReq.Username, user.UserName)
		s.Equal(*updateReq.FirstName, user.FirstName)
		s.Equal(*updateReq.IsTMA, user.IsTMA)
		s.Equal(updateReq.UserStatus, user.Status)
		s.Equal(userID, user.ID)
		s.Equal(req.TelegramID, user.TelegramID)
	})

	s.Run("successful update user info by telegramID", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		req := createTelegramUserRequest()
		userID, err := s.repo.CreateTelegramUser(ctx, req)
		s.NoError(err)
		s.True(userID > 0)

		updateReq := domain.UpdateUserInfoRequest{
			ProfileURL: utils.Ptr(uuid.NewString()),
			Username:   utils.Ptr(uuid.NewString()),
			FirstName:  utils.Ptr(uuid.NewString()),
			IsTMA:      utils.Ptr(!req.IsTMA),
			TelegramID: req.TelegramID,
			UserStatus: domain.UserStatusDeactivated,
		}
		err = s.repo.UpdateUserInfo(ctx, updateReq)
		s.NoError(err)

		user, err := s.repo.GetTelegramUserByID(ctx, userID)
		s.NoError(err)

		s.Equal(*updateReq.ProfileURL, user.ProfileURL)
		s.Equal(*updateReq.Username, user.UserName)
		s.Equal(*updateReq.FirstName, user.FirstName)
		s.Equal(*updateReq.IsTMA, user.IsTMA)
		s.Equal(updateReq.UserStatus, user.Status)
		s.Equal(userID, user.ID)
		s.Equal(req.TelegramID, user.TelegramID)
	})
}
