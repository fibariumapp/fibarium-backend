package toncenter_test

import (
	"context"
	"testing"
	"time"

	"tma-backend/internal/domain"
	"tma-backend/internal/services/toncenter"

	"fibarium/go-kit/constants"
	"fibarium/go-kit/log"

	"github.com/stretchr/testify/assert"
)

func TestService_GetNftItems(t *testing.T) {
	logger := log.New(log.Config{LogLevel: "info"}, constants.ServiceEnvironmentDev)
	svc := toncenter.NewService(toncenter.Config{URL: "https://toncenter.com", RPS: 1}, logger)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	t.Run("should return items", func(t *testing.T) {
		items, err := svc.GetNftItemOwner(ctx, domain.NFTItemDataRequest{
			MinterAddress: "EQC3dNlesgVD8YbAazcauIrXBPfiVhMMr5YYk2in0Mtsz0Bz",
			OwnerAddress:  "UQAAjw7MBB_2-DvNKsjtOAPJBeqTK8iiDl8Xyv37zbIRbKrt",
		})
		assert.NoError(t, err)
		assert.NotEmpty(t, items)
	})

	t.Run("should return empty", func(t *testing.T) {
		items, err := svc.GetNftItemOwner(ctx, domain.NFTItemDataRequest{
			MinterAddress: "UQAAjw7MBB_2-DvNKsjtOAPJBeqTK8iiDl8Xyv37zbIRbKrt",
			OwnerAddress:  "UQAAjw7MBB_2-DvNKsjtOAPJBeqTK8iiDl8Xyv37zbIRbKrt",
		})
		assert.NoError(t, err)
		assert.Empty(t, items)
	})
}
