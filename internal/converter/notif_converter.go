package converter

import (
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
)

func DtoNotifEventToDtoNotifyRequest(event dto.NotifEvent, req *dto.NotifyRequest) {
	req.UserID = event.UserID
	req.Message = event.Message
}
