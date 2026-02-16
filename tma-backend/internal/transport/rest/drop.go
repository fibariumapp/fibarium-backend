package rest

import (
	"context"

	"tma-backend/internal/pkg/rest/v1"
)

func (h *Handler) EventNftDrop(ctx context.Context, req []rest.EventNftDropReqItem) error {
	//go func() {
	//	err := h.us.TgApp.CreateEventNftDrop(context.Background(), req)
	//	if err != nil {
	//		h.logger.Error("ERROR HANDLER", zap.Error(err))
	//		return
	//	}
	//
	//	h.logger.Info("EventNftDrop OK")
	//}()

	return nil
}
