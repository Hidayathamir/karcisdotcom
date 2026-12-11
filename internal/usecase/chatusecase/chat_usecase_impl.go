package chatusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/converter"
	"github.com/Hidayathamir/karcisdotcom/internal/dto"
	"github.com/Hidayathamir/karcisdotcom/internal/entity"
	"github.com/Hidayathamir/karcisdotcom/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
)

func (u *ChatUsecaseImpl) CountUnread(ctx context.Context) (dto.UnreadChatCountResponse, error) {
	userAuth := ctxuserauth.Get(ctx)
	total, err := u.ChatRepository.CountUnread(ctx, u.DB, userAuth.ID)
	if err != nil {
		return dto.UnreadChatCountResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).CountUnread")
	}
	return dto.UnreadChatCountResponse{UnreadCount: total}, nil
}

func (u *ChatUsecaseImpl) GetThread(ctx context.Context, req dto.GetThreadRequest) (dto.ThreadResponse, error) {
	userAuth := ctxuserauth.Get(ctx)
	cursor, hasCursor, err := req.Page.DecodeCursor()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ThreadResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetThread")
	}
	var cursorCreatedAt time.Time
	var cursorID int64
	if hasCursor {
		cursorCreatedAt = cursor.CreatedAt
		cursorID = cursor.ID
	}
	limit := req.Page.NormalizedLimit()
	chatList := entity.ChatList{}
	err = u.ChatRepository.FindThread(ctx, u.DB, &chatList, userAuth.ID, req.PeerID, cursorCreatedAt, cursorID, limit+1)
	if err != nil {
		return dto.ThreadResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetThread")
	}
	hasMore := len(chatList) > limit
	if hasMore {
		chatList = chatList[:limit]
	}
	res := dto.ChatResponseList{}
	converter.EntityChatListToDtoChatResponseList(chatList, &res)
	var lastCreatedAt time.Time
	var lastID int64
	if len(chatList) > 0 {
		last := chatList[len(chatList)-1]
		lastCreatedAt = last.CreatedAt
		lastID = last.ID
	}
	return dto.PageFrom(res, hasMore, lastCreatedAt, lastID), nil
}

func (u *ChatUsecaseImpl) ListConversations(ctx context.Context) (dto.ConversationsResponse, error) {
	userAuth := ctxuserauth.Get(ctx)
	conversations := entity.ConversationList{}
	err := u.ChatRepository.ListConversations(ctx, u.DB, &conversations, userAuth.ID)
	if err != nil {
		return dto.ConversationsResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).ListConversations")
	}
	seen := map[int64]struct{}{}
	ids := make([]int64, 0, len(conversations))
	for i := range conversations {
		peerID := conversations[i].PeerID
		if _, ok := seen[peerID]; ok {
			continue
		}
		seen[peerID] = struct{}{}
		ids = append(ids, peerID)
	}
	nameByID := map[int64]string{}
	usernameByID := map[int64]string{}
	if len(ids) > 0 {
		userList := entity.UserList{}
		err = u.UserRepository.FindByIDs(ctx, u.DB, &userList, ids)
		if err != nil {
			return dto.ConversationsResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).ListConversations")
		}
		for i := range userList {
			nameByID[userList[i].ID] = userList[i].Name
			usernameByID[userList[i].ID] = userList[i].Username
		}
	}
	res := dto.ConversationResponseList{}
	for i := range conversations {
		conversation := conversations[i]
		lastChat := dto.ChatResponse{}
		converter.EntityChatToDtoChatResponse(conversation.LastChat, &lastChat)
		res = append(res, dto.ConversationResponse{
			PeerID:       conversation.PeerID,
			PeerName:     nameByID[conversation.PeerID],
			PeerUsername: usernameByID[conversation.PeerID],
			LastChat:     lastChat,
			UnreadCount:  conversation.UnreadCount,
		})
	}
	return dto.ConversationsResponse{Data: res}, nil
}

func (u *ChatUsecaseImpl) MarkRead(ctx context.Context, req dto.MarkChatReadRequest) error {
	userAuth := ctxuserauth.Get(ctx)
	_, err := u.ChatRepository.MarkThreadRead(ctx, u.DB, userAuth.ID, req.PeerID, time.Now())
	if err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).MarkRead")
	}
	return nil
}

func (u *ChatUsecaseImpl) Send(ctx context.Context, req dto.SendChatRequest) (dto.ChatResponse, error) {
	userAuth := ctxuserauth.Get(ctx)
	content := strings.TrimSpace(req.Content)
	if content == "" {
		err := errkit.SetCode(errors.New("content is required"), http.StatusBadRequest)
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	if req.RecipientID == userAuth.ID {
		err := errkit.SetCode(errors.New("cannot chat yourself"), http.StatusBadRequest)
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	recipient := entity.User{}
	err := u.UserRepository.FindByID(ctx, u.DB, &recipient, req.RecipientID)
	if err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	chat := entity.Chat{
		SenderID:    userAuth.ID,
		RecipientID: req.RecipientID,
		Content:     content,
	}
	err = u.ChatRepository.Create(ctx, u.DB, &chat)
	if err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	res := dto.ChatResponse{}
	converter.EntityChatToDtoChatResponse(chat, &res)
	notification := dto.NotificationResponse{
		ID:        chat.ID,
		ActorID:   chat.SenderID,
		ActorName: recipient.Name,
		Type:      "chat",
		CreatedAt: chat.CreatedAt,
	}
	err = u.NotificationPublisher.Publish(ctx, chat.RecipientID, notification)
	if err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	logkit.Logger.WithContext(ctx).WithField("chat", res).Debug("chat published")
	return res, nil
}
