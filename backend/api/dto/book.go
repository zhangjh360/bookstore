package dto

type BookListQuery struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"page_size"`
	Keyword   string `form:"keyword"`
	CategoryID uint  `form:"category_id"`
	SortBy    string `form:"sort_by"` // price_asc, price_desc, created_at
}

type BookResponse struct {
	ID          uint     `json:"id"`
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	ISBN        string   `json:"isbn"`
	Publisher   string   `json:"publisher"`
	PublishDate string   `json:"publish_date"`
	Pages       int      `json:"pages"`
	Price       float64  `json:"price"`
	Stock       int      `json:"stock"`
	Description string   `json:"description"`
	Cover       string   `json:"cover"`
	Categories  []CategoryResponse `json:"categories"`
	CreatedAt   string   `json:"created_at"`
}

type BookCreateRequest struct {
	Title       string   `json:"title" binding:"required"`
	Author      string   `json:"author" binding:"required"`
	ISBN        string   `json:"isbn" binding:"required"`
	Publisher   string   `json:"publisher"`
	PublishDate string   `json:"publish_date"`
	Pages       int      `json:"pages"`
	Price       float64  `json:"price" binding:"required,gt=0"`
	Stock       int      `json:"stock" binding:"required,gte=0"`
	Description string   `json:"description"`
	Cover       string   `json:"cover"`
	CategoryIDs []uint   `json:"category_ids"`
}

type BookUpdateRequest struct {
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	ISBN        string   `json:"isbn"`
	Publisher   string   `json:"publisher"`
	PublishDate string   `json:"publish_date"`
	Pages       int      `json:"pages"`
	Price       float64  `json:"price" binding:"gt=0"`
	Stock       int      `json:"stock" binding:"gte=0"`
	Description string   `json:"description"`
	Cover       string   `json:"cover"`
	CategoryIDs []uint   `json:"category_ids"`
}
