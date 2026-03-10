package dto

type CategoryResponse struct {
	ID        uint               `json:"id"`
	Name      string             `json:"name"`
	Slug      string             `json:"slug"`
	ParentID  *uint              `json:"parent_id"`
	Sort      int                `json:"sort"`
	Children  []CategoryResponse `json:"children,omitempty"`
}

type CategoryCreateRequest struct {
	Name     string `json:"name" binding:"required"`
	Slug     string `json:"slug" binding:"required"`
	ParentID *uint  `json:"parent_id"`
	Sort     int    `json:"sort"`
}

type CategoryUpdateRequest struct {
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	ParentID *uint  `json:"parent_id"`
	Sort     int    `json:"sort"`
}
