package tgapp

import (
	"context"
	"errors"
	"strconv"

	v1 "tma-backend/events/v1"
	"tma-backend/internal/domain"
	"tma-backend/internal/pkg/rest/v1"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type NftDrop struct {
	Contract string
	Owner    string
}

func (s *Service) CreateEventNftDrop(ctx context.Context, items []rest.EventNftDropReqItem) error {
	var count uint32
	for i := range items {
		v, err := s.repo.GetFibariumFrens(ctx, domain.GetFibariumFrensRequest{OwnerAddress: items[i].Owner})
		if err != nil && !errors.Is(err, domain.ErrEntityNotFound) {
			s.logger.Error("CreateEventNftDrop: get fibarium frens", zap.Any("item", items[i]), zap.Error(err))

			continue
		}

		if v.ID > 0 {
			continue
		}

		data := v1.TonIndexerEvent{
			Hash:               uuid.NewString(),
			ContractRawAddress: items[i].Contract,
			OwnerRawAddress:    items[i].Owner,
			Type:               v1.TonIndexerEventType_TonIndexerEventTypeNftItemTransfer,
			Workchain:          0,
			BlockSeqno:         0,
			Shard:              0,
			Content: &v1.TonIndexerEvent_NftItemData{
				NftItemData: &v1.TonIndexerNftMetadata{
					MinterRawAddress: s.cfg.Frens.Collection,
					Index:            uint64(i),
					Name:             "Fibarium Frens #" + strconv.Itoa(i+1),
					Description:      "A unique NFT from the Fibarium Frens collection. Holders gain access to thrilling social tournaments on https://t.me/FibariumBot, exclusive community benefits, and special holder bonuses.",
					Image:            "copper.jpg",
					Attributes: []byte(`[
    {
      "trait_type": "Outfit",
      "value": "Magic robe"
    },
    {
      "trait_type": "Crown",
      "value": "Copper"
    },
    {
      "trait_type": "Rarity",
      "value": "Copper"
    }
  ]
`),
				},
			},
		}

		err = s.indexerSvc.TonIndexerEventHandler(ctx, &data)
		if err != nil {
			s.logger.Error("TonIndexerEventHandler: ERROR handle", zap.Any("item", items[i]), zap.Error(err))
			continue
		}

		s.logger.Info("transferred drop for", zap.Any("item", items[i]))
		count++
	}

	s.logger.Info("created nft drop", zap.Uint32("count", count))
	return nil
}
