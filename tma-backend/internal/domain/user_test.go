package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"fibarium/go-kit/utils"
)

func Test_UserBooster_CanBeStarted(t *testing.T) {
	t.Run("user booster can be started without started_at time", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{}
		assert.True(t, v.CanBeStarted(currentTime))
	})

	t.Run("user booster can be started", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{
			StartedAt: utils.Ptr(currentTime.Add(-1 * time.Minute)),
		}
		assert.True(t, v.CanBeStarted(currentTime))
	})

	t.Run("user booster can not be started", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{
			StartedAt: utils.Ptr(currentTime.Add(time.Minute)),
		}
		assert.False(t, v.CanBeStarted(currentTime))
	})
}

func Test_UserBooster_CanBeCompleted(t *testing.T) {
	t.Run("user booster can be completed without completed_at time", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{}
		assert.True(t, v.CanBeCompleted(currentTime))
	})

	t.Run("user booster can be completed", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{
			CompletedAt: utils.Ptr(currentTime.Add(-1 * time.Minute)),
		}
		assert.True(t, v.CanBeCompleted(currentTime))
	})

	t.Run("user booster can not be started", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{
			CompletedAt: utils.Ptr(currentTime.Add(time.Minute)),
		}
		assert.False(t, v.CanBeCompleted(currentTime))
	})
}

func Test_UserBooster_Completed(t *testing.T) {
	t.Run("user booster can be completed without completed_at time", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{}
		assert.False(t, v.Completed(currentTime))
	})

	t.Run("user booster can be completed", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{
			CompletedAt: utils.Ptr(currentTime.Add(-1 * time.Minute)),
		}
		assert.True(t, v.Completed(currentTime))
	})

	t.Run("user booster can not be started", func(t *testing.T) {
		currentTime := time.Now().UTC()
		v := UserBooster{
			CompletedAt: utils.Ptr(currentTime.Add(time.Minute)),
		}
		assert.False(t, v.Completed(currentTime))
	})
}
