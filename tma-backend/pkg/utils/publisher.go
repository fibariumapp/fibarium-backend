package utils

import (
	"context"
	"time"

	v1 "fibarium/notification/pkg/api/notification/v1"
)

type publisherSvc interface {
	NotificationInternalMsgSend(ctx context.Context, data *v1.NotificationEvent) error
}

func SendInternalErrorMessage(publisherSvc publisherSvc, text string) error {
	return publisherSvc.NotificationInternalMsgSend(context.Background(), &v1.NotificationEvent{
		Text:      text,
		Service:   v1.ExternalService_Telegram,
		Type:      v1.MessageType_InternalServiceError,
		ParseMode: v1.ParseMode_Markdown,
		TgPayload: &v1.TgPayload{
			DisableNotification:   false,
			DisableWebPagePreview: true,
		},
		CreatedAt: time.Now().UTC().Unix(),
	})
}
