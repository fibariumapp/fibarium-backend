package indexer

import (
	"context"
	"fmt"

	v1 "tma-backend/events/v1"
	"tma-backend/internal/domain"
	"tma-backend/pkg/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *Service) WorkerFibariumFrensOwnership(ctx context.Context) error {
	items, err := s.tonSvc.GetNftItemOwner(ctx, domain.NFTItemDataRequest{
		MinterAddress: s.cfg.Frens.Collection,
	})
	if err != nil {
		_ = utils.SendInternalErrorMessage(s.publisherSvc, fmt.Sprintf("WorkerFibariumFrensOwnership.tonSvc: get nft fibarium frens collection owners %s", err.Error()))
		return fmt.Errorf("WorkerFibariumFrensOwnership.tonSvc: get nft fibarium frens collection owners %w", err)
	}

	mapNftItemOwner := make(map[string]string, len(items))
	for i := range items {
		mapNftItemOwner[items[i].ItemAddress] = items[i].OwnerAddress
	}

	frens, err := s.repo.GetFibariumFrensList(ctx)
	if err != nil {
		return fmt.Errorf("WorkerFibariumFrensOwner.repo.GetFibariumFrensList: %w", err)
	}

	var changes []domain.ChangeFibariumFrensOwnership
	for i := range frens {
		owner, ok := mapNftItemOwner[frens[i].Address]
		if !ok {
			continue
		}

		if frens[i].OwnerAddress == owner {
			continue
		}

		changes = append(changes, domain.ChangeFibariumFrensOwnership{
			Index:            frens[i].Index,
			ItemAddress:      frens[i].Address,
			NewOwnerAddress:  owner,
			PrevOwnerAddress: frens[i].OwnerAddress,
		})
	}

	if len(changes) == 0 {
		return nil
	}

	s.logger.Info("WorkerFibariumFrensOwnership changed fibarium frens owners", zap.Int("count", len(changes)))

	for i := range changes {
		err = s.TonIndexerEventHandler(ctx, &v1.TonIndexerEvent{
			Hash:               uuid.NewString(),
			ContractRawAddress: changes[i].ItemAddress,
			OwnerRawAddress:    changes[i].NewOwnerAddress,
			Type:               v1.TonIndexerEventType_TonIndexerEventTypeNftItemTransfer,
			Content: &v1.TonIndexerEvent_NftItemData{
				NftItemData: &v1.TonIndexerNftMetadata{
					MinterRawAddress: s.cfg.Frens.Collection,
					Index:            uint64(i),
				},
			},
		})
		if err != nil {
			s.logger.Info("WorkerFibariumFrensOwnership TonIndexerEventHandler", zap.Any("req", changes[i]))
		}
	}

	return nil
}
