package dto

// SaveImageRequest is the JSON body for POST /api/images/_save. The saver comes
// from the auth context.
type SaveImageRequest struct {
	ImageID int64 `json:"image_id" validate:"required"`
}

// UnsaveImageRequest is the input for DELETE /api/images/:imageId/save. The
// saver comes from the auth context.
type UnsaveImageRequest struct {
	ImageID int64 `json:"-" validate:"required"`
}

// SavedPostsRequest is the input for GET /api/saved. The owner comes from the
// auth context; Page carries the cursor pagination input.
type SavedPostsRequest struct {
	Page PageRequest
}

// SavedPostsResponse is the current user's saved images, newest saved first.
type SavedPostsResponse = CursorPage[ImageResponseList]
