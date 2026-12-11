package notifusecase

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
)

// createAndPush persists the notification then best-effort pushes it to any
// live connection. Self-actions are dropped here so every call site gets the
// rule for free.
func (u *NotifUsecaseImpl) createAndPush(ctx context.Context, req dto.NotifyRequest) error {
	if req.ActorID == req.UserID {
		return nil
	}
	notification := entity.Notification{}
	notification.UserID = req.UserID
	notification.ActorID = req.ActorID
	notification.Type = req.Type
	notification.ImageID = req.ImageID
	if !notification.IsValid() {
		err := errors.New("unknown notification type")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).createAndPush")
	}
	err := u.NotificationRepository.Create(ctx, u.DB, &notification)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).createAndPush")
	}
	actor := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &actor, req.ActorID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).createAndPush")
	}
	res := dto.NotificationResponse{}
	res.ID = notification.ID
	res.ActorID = notification.ActorID
	res.ActorName = actor.Name
	res.Type = notification.Type
	res.ImageID = notification.ImageID
	res.IsRead = notification.IsRead
	res.CreatedAt = notification.CreatedAt
	err = u.NotificationPublisher.Publish(ctx, notification.UserID, res)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).createAndPush")
	}
	logkit.Logger.WithContext(ctx).WithField("notification", res).Debug("notification published")
	return nil
}

func (u *NotifUsecaseImpl) List(ctx context.Context, req dto.NotificationsRequest) (dto.NotificationsResponse, error) {
	userAuth := ctxuserauth.Get(ctx)
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.NotificationsResponse{}, errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).List")
	}
	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}
	limit := req.Page.NormalizedLimit()
	notificationList := entity.NotificationList{}
	err = u.NotificationRepository.FindByUserID(ctx, u.DB, &notificationList, userAuth.ID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.NotificationsResponse{}, errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).List")
	}
	hasMore := len(notificationList) > limit
	if hasMore {
		notificationList = notificationList[:limit]
	}
	res := dto.NotificationResponseList{}
	converter.EntityNotificationListToDtoNotificationResponseList(notificationList, &res)
	err = u.attachActorNames(ctx, notificationList, &res)
	if err != nil {
		return dto.NotificationsResponse{}, errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).List")
	}
	var lastCreatedAt time.Time
	var lastID int64
	if len(notificationList) > 0 {
		last := notificationList[len(notificationList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}
	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

// attachActorNames batch-loads the distinct actors so the list is one extra
// query regardless of page size.
func (u *NotifUsecaseImpl) attachActorNames(ctx context.Context, notificationList entity.NotificationList, res *dto.NotificationResponseList) error {
	seen := map[int64]struct{}{}
	ids := make([]int64, 0, len(notificationList))
	for i := range notificationList {
		actorID := notificationList[i].ActorID
		if _, ok := seen[actorID]; ok {
			continue
		}
		seen[actorID] = struct{}{}
		ids = append(ids, actorID)
	}
	if len(ids) == 0 {
		return nil
	}
	userList := entity.UserList{}
	err := u.UserRepository.FindByIDs(ctx, u.DB, &userList, ids)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).attachActorNames")
	}
	nameByID := make(map[int64]string, len(userList))
	for i := range userList {
		nameByID[userList[i].ID] = userList[i].Name
	}
	for i := range *res {
		(*res)[i].ActorName = nameByID[(*res)[i].ActorID]
	}
	return nil
}

func (u *NotifUsecaseImpl) MarkRead(ctx context.Context, req dto.MarkNotificationReadRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).MarkRead")
	}
	userAuth := ctxuserauth.Get(ctx)
	affected, err := u.NotificationRepository.MarkReadByID(ctx, u.DB, userAuth.ID, req.NotificationID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).MarkRead")
	}
	if affected == 0 {
		err := errors.New("notification not found")
		err = errkit.SetCode(err, http.StatusNotFound)
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).MarkRead")
	}
	return nil
}

func (u *NotifUsecaseImpl) MarkAllRead(ctx context.Context) error {
	userAuth := ctxuserauth.Get(ctx)
	_, err := u.NotificationRepository.MarkAllReadByUserID(ctx, u.DB, userAuth.ID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).MarkAllRead")
	}
	return nil
}

func (u *NotifUsecaseImpl) CountUnread(ctx context.Context) (dto.UnreadCountResponse, error) {
	userAuth := ctxuserauth.Get(ctx)
	count, err := u.NotificationRepository.CountUnreadByUserID(ctx, u.DB, userAuth.ID)
	if err != nil {
		return dto.UnreadCountResponse{}, errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).CountUnread")
	}
	return dto.UnreadCountResponse{UnreadCount: count}, nil
}

func (u *NotifUsecaseImpl) Notify(ctx context.Context, req dto.NotifyRequest) error {
	err := u.createAndPush(ctx, req)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).Notify")
	}
	return nil
}

// SyncMentions makes the mention notification set for one source match the
// resolved user ids: new targets are inserted (once per actor/source) and
// targets no longer mentioned are removed. Removal is scoped to the source and
// to type=mention, so unrelated notifications are never touched.
func (u *NotifUsecaseImpl) SyncMentions(ctx context.Context, req dto.SyncNotificationMentionsRequest) error {
	switch req.SourceType {
	case entity.NotificationSourceImage, entity.NotificationSourceComment:
	default:
		err := errors.New("unknown mention source type")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
	}

	desired := mentionedUserIDs(req.UserIDs, req.ActorID)

	existing, err := u.NotificationRepository.FindMentionedUserIDsBySource(ctx, u.DB, req.SourceType, req.SourceID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
	}

	err = u.NotificationRepository.DeleteMentionsExceptUsers(ctx, u.DB, req.SourceType, req.SourceID, desired)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
	}

	toAdd := difference(desired, existing)
	if len(toAdd) == 0 {
		return nil
	}

	actor := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &actor, req.ActorID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
	}

	for _, userID := range toAdd {
		notification := entity.Notification{
			UserID:     userID,
			ActorID:    req.ActorID,
			Type:       entity.NotificationTypeMention,
			ImageID:    req.ImageID,
			SourceType: req.SourceType,
			SourceID:   req.SourceID,
		}
		inserted, err := u.NotificationRepository.CreateMentionIfAbsent(ctx, u.DB, &notification)
		if err != nil {
			return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
		}
		if !inserted {
			continue
		}

		res := dto.NotificationResponse{
			ID:        notification.ID,
			ActorID:   notification.ActorID,
			ActorName: actor.Name,
			Type:      notification.Type,
			ImageID:   notification.ImageID,
			IsRead:    notification.IsRead,
			CreatedAt: notification.CreatedAt,
		}
		err = u.NotificationPublisher.Publish(ctx, notification.UserID, res)
		if err != nil {
			return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncMentions")
		}
		logkit.Logger.WithContext(ctx).WithField("notification", res).Debug("mention notification published")
	}

	return nil
}

// mentionedUserIDs drops empty, self and repeated targets while keeping the
// first-seen order.
func mentionedUserIDs(userIDs []int64, actorID int64) []int64 {
	result := make([]int64, 0, len(userIDs))
	seen := make(map[int64]struct{}, len(userIDs))
	for _, userID := range userIDs {
		if userID == 0 || userID == actorID {
			continue
		}
		if _, exists := seen[userID]; exists {
			continue
		}
		seen[userID] = struct{}{}
		result = append(result, userID)
	}
	return result
}

// difference returns the values in want that are not present in have.
func difference(want []int64, have []int64) []int64 {
	haveSet := make(map[int64]struct{}, len(have))
	for _, value := range have {
		haveSet[value] = struct{}{}
	}

	result := make([]int64, 0, len(want))
	for _, value := range want {
		if _, exists := haveSet[value]; exists {
			continue
		}
		result = append(result, value)
	}
	return result
}

// SyncTags makes the tag notification set for an image match the resolved
// user ids: newly tagged users get one notification and users no longer tagged
// lose theirs. An empty set clears the image's tag notifications, which is how
// a delete path removes them.
func (u *NotifUsecaseImpl) SyncTags(ctx context.Context, req dto.SyncNotificationTagsRequest) error {
	if req.ImageID <= 0 {
		err := errors.New("image id is required")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
	}

	desired := mentionedUserIDs(req.UserIDs, req.ActorID)

	existing, err := u.NotificationRepository.FindTaggedUserIDsByImageID(ctx, u.DB, req.ImageID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
	}

	err = u.NotificationRepository.DeleteTagsExceptUsers(ctx, u.DB, req.ImageID, desired)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
	}

	toAdd := difference(desired, existing)
	if len(toAdd) == 0 {
		return nil
	}

	actor := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &actor, req.ActorID)
	if err != nil {
		return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
	}

	for _, userID := range toAdd {
		notification := entity.Notification{
			UserID:  userID,
			ActorID: req.ActorID,
			Type:    entity.NotificationTypeTag,
			ImageID: req.ImageID,
		}
		inserted, err := u.NotificationRepository.CreateTagIfAbsent(ctx, u.DB, &notification)
		if err != nil {
			return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
		}
		if !inserted {
			continue
		}

		res := dto.NotificationResponse{
			ID:        notification.ID,
			ActorID:   notification.ActorID,
			ActorName: actor.Name,
			Type:      notification.Type,
			ImageID:   notification.ImageID,
			IsRead:    notification.IsRead,
			CreatedAt: notification.CreatedAt,
		}
		err = u.NotificationPublisher.Publish(ctx, notification.UserID, res)
		if err != nil {
			return errkit.AddFuncName(err, "notifusecase.(*NotifUsecaseImpl).SyncTags")
		}
		logkit.Logger.WithContext(ctx).WithField("notification", res).Debug("tag notification published")
	}

	return nil
}
