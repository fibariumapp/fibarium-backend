package domain_test

import (
	"testing"
	"time"

	"tma-backend/internal/domain"

	"github.com/stretchr/testify/assert"
)

func Test_BoosterTimeRange(t *testing.T) {
	t.Run("without time range", func(t *testing.T) {
		b := domain.Booster{}

		started, completed := b.GetTimeRange(time.Now().UTC())
		assert.Equal(t, (*time.Time)(nil), started)
		assert.Equal(t, (*time.Time)(nil), completed)
	})

	t.Run("with started time", func(t *testing.T) {
		currentTime, err := time.Parse("2006-01-02 00:00:00", "2006-01-02 00:00:00")
		assert.NoError(t, err)

		b := domain.Booster{WarmupTime: 604800}

		mustBeTime, err := time.Parse("2006-01-02 00:00:00", "2006-01-09 00:00:00")
		assert.NoError(t, err)

		started, completed := b.GetTimeRange(currentTime)
		assert.Equal(t, mustBeTime, *started)
		assert.Equal(t, (*time.Time)(nil), completed)
	})

	t.Run("with started and completed time", func(t *testing.T) {
		currentTime, err := time.Parse("2006-01-02 00:00:00", "2006-01-02 00:00:00")
		assert.NoError(t, err)

		b := domain.Booster{WarmupTime: 604800, LifeTime: 86400}

		mustBeTimeStarted, err := time.Parse("2006-01-02 00:00:00", "2006-01-09 00:00:00")
		assert.NoError(t, err)

		mustBeTimeCompleted, err := time.Parse("2006-01-02 00:00:00", "2006-01-10 00:00:00")
		assert.NoError(t, err)

		started, completed := b.GetTimeRange(currentTime)
		assert.Equal(t, mustBeTimeStarted, *started)
		assert.Equal(t, mustBeTimeCompleted, *completed)
	})

	t.Run("with completed time", func(t *testing.T) {
		currentTime, err := time.Parse("2006-01-02 00:00:00", "2006-01-02 00:00:00")
		assert.NoError(t, err)

		b := domain.Booster{LifeTime: 86400}

		mustBeTimeCompleted, err := time.Parse("2006-01-02 00:00:00", "2006-01-03 00:00:00")
		assert.NoError(t, err)

		started, completed := b.GetTimeRange(currentTime)
		assert.Equal(t, (*time.Time)(nil), started)
		assert.Equal(t, mustBeTimeCompleted, *completed)
	})
}
