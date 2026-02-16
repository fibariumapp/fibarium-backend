package alarm

import (
	"fmt"
	"time"

	v1 "fibarium/notification/pkg/api/notification/v1"
)

func ErrorMessage(title, text string) *v1.NotificationEvent {
	return &v1.NotificationEvent{
		Text:      fmt.Sprintf("%s\nCreatedAt:%s\n%s", title, time.Now().Format("2006-01-02 15:04:05"), text),
		Service:   v1.ExternalService_Telegram,
		Type:      v1.MessageType_InternalServiceError,
		ParseMode: v1.ParseMode_Markdown,
		CreatedAt: time.Now().UTC().Unix(),
		TgPayload: &v1.TgPayload{
			DisableNotification: false,
		},
	}
}
