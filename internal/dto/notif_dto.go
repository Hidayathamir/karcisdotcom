package dto

type NotifyRequest struct {
	UserID  int64  `json:"user_id"`
	ActorID int64  `json:"actor_id"`
	Type    string `json:"type"`
	ImageID int64  `json:"image_id"`
	Message string `json:"message"`
}

type NotifEvent struct {
	UserID  int64  `json:"user_id"`
	Message string `json:"message"`
}

// MentionSyncEvent is the outbox payload for the mention.sync topic. It carries
// only the source reference: the consumer re-reads the current text so a
// re-parse after an update and a removal after a delete converge regardless of
// the order events are delivered in.
type MentionSyncEvent struct {
	SourceType string `json:"source_type"`
	SourceID   int64  `json:"source_id"`
}

// SyncMentionsRequest is the consumer-side request for one source.
type SyncMentionsRequest struct {
	SourceType string
	SourceID   int64
}

// SyncNotificationMentionsRequest is the resolved mention set for a source:
// the mentioned user ids are already matched, de-duplicated and self-filtered.
type SyncNotificationMentionsRequest struct {
	SourceType string
	SourceID   int64
	ActorID    int64
	ImageID    int64
	UserIDs    []int64
}

// SyncNotificationTagsRequest is the resolved tag set for an image. An empty
// UserIDs clears every tag notification for the image.
type SyncNotificationTagsRequest struct {
	ImageID int64
	ActorID int64
	UserIDs []int64
}
