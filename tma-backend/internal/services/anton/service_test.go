package anton_test

import (
	"context"
	"testing"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/anton"

	"github.com/stretchr/testify/assert"
	"fibarium/go-kit/constants"
	"fibarium/go-kit/log"
)

func TestService_GetNftItems(t *testing.T) {
	logger := log.New(log.Config{LogLevel: "info"}, constants.ServiceEnvironmentDev)
	svc := anton.NewService(anton.Config{URL: "X"}, logger)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	t.Run("should return items", func(t *testing.T) {
		items, err := svc.GetNftItemOwner(ctx, domain.NFTItemDataRequest{
			MinterAddress: "0:43317aa0d9870698c9e7e7f6d71badf2fa187f60d574771fb2971faf2f7bff59",
			OwnerAddress:  "0:071fcf8683dce8ea7824653706154af1e70065d232bd4f3644dfe06cf5e66eb2",
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, items)
	})
}
