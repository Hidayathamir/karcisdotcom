package dto

// HashtagImagesRequest is the input for GET /api/hashtags/:tag/images. Tag is
// the hashtag body without the leading '#'; Page carries the cursor pagination
// input. Results are newest first.
type HashtagImagesRequest struct {
	Tag  string `validate:"required,max=100"`
	Page PageRequest
}

// HashtagImagesResponse is a page of images carrying one hashtag, newest first.
// Tag echoes the normalized tag the page belongs to.
type HashtagImagesResponse struct {
	Tag string `json:"tag"`
	CursorPage[ImageResponseList]
}

// SyncImageHashtagsRequest re-derives an image's hashtag links from its caption.
// It runs inside the caller's transaction so the caption and its tags commit
// together.
type SyncImageHashtagsRequest struct {
	ImageID int64
	Caption string
}

// RemoveImageHashtagsRequest drops an image's hashtag links. The hashtag rows
// themselves are shared and stay.
type RemoveImageHashtagsRequest struct {
	ImageID int64
}
