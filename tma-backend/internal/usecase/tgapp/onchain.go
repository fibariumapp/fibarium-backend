package tgapp

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"tma-backend/internal/domain"

	jsoniter "github.com/json-iterator/go"
	"github.com/tonkeeper/tonapi-go"
)

func (s *Service) bindOnchainBalance(ctx context.Context, req CreateUserPropertyReq) error {
	state, err := s.repo.GetUserTaskState(ctx, req.PropertyID, req.UserID)
	if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
		return err
	}

	if state.ID > 0 {
		return domain.ErrPropertyBound
	}

	user, err := s.userSvc.GetUserByID(ctx, req.UserID)
	if err != nil {
		return err
	}

	if user.TonWallet == nil {
		return domain.ErrTonWalletEmpty
	}

	claimTask, ok := req.PropertyData.(*domain.OnchainActionTask)
	if !ok {
		return nil
	}

	var data jsoniter.RawMessage
	if claimTask.Balance == 0 && claimTask.Address != "" { // nft owner
		result, err := s.tonCenterSvc.GetNftItemOwner(ctx, domain.NFTItemDataRequest{
			MinterAddress: claimTask.Address,
			OwnerAddress:  *user.TonWallet,
		})
		if err != nil {
			return fmt.Errorf("bindOnchainBalance.GetNftItemOwner: collection: %s wallet: %s %w", claimTask.Address, *user.TonWallet, err)
		}

		if len(result) == 0 {
			return domain.ErrPropertyConditionIgnored
		}

		data = jsoniter.RawMessage(`{"task":"nft-holder", "collection":` + claimTask.Address + `}`)
	} else if claimTask.Balance > 0 {
		account, err := s.tonApiClient.GetAccount(ctx, tonapi.GetAccountParams{AccountID: *user.TonWallet})
		if err != nil {
			return fmt.Errorf("bindOnchainBalance.GetAccount: account: %s needBalance: %d %w", *user.TonWallet, claimTask.Balance, err)
		}

		if account.Balance < claimTask.Balance {
			return domain.ErrPropertyConditionIgnored
		}

		data = jsoniter.RawMessage(`{"task":"ton-holder", "need_balance":` + strconv.Itoa(int(claimTask.Balance)) + `, "have":` + strconv.Itoa(int(account.Balance)) + `}`)
	}

	err = s.repo.CreateUserProperty(ctx, domain.CreateRepoUserPropertyReq{
		UserID:     req.UserID,
		PropertyID: req.PropertyID,
		Data:       data,
		Points:     req.Points,
	})
	if err != nil {
		return err
	}

	return nil
}
