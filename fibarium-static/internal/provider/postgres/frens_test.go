package postgres_test

import (
	"context"
	"time"

	"github.com/google/uuid"
)

func (s *TestSuite) TestGetFrensMetadata() {
	s.Run("test GetFrensMetadata: positive case", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		_, err := s.repo.GetConnection().Exec(ctx, "truncate fibarium_frens cascade")
		s.NoError(err)

		_, err = s.repo.GetConnection().Exec(ctx, "truncate nft_collections cascade")
		s.NoError(err)

		var collectionID uint32
		err = s.repo.GetConnection().QueryRow(ctx, `insert into nft_collections(address, chain_id) values ($1, $2) returning id`, uuid.NewString(), 1).Scan(&collectionID)
		s.NoError(err)

		size := 50
		for i := 0; i < size; i++ {
			_, err = s.repo.GetConnection().Exec(
				ctx, `insert into fibarium_frens(nft_collection_id, index, address, owner_address, name, description, image, rarity, attributes)
				 values ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
				collectionID, i+1, uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(),
				`{"test":"test"}`,
			)
			s.NoError(err)
		}

		item, err := s.repo.GetFrensNFT(ctx, 1)
		s.NoError(err)
		s.NotEmpty(item.Name)
		s.NotEmpty(item.Description)
		s.NotEmpty(item.Attributes)
	})
}
