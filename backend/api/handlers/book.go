package handlers

import (
	"bookstore/api/dto"
	"bookstore/models"
	"bookstore/services"
	"bookstore/utils"
	"strconv"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BookHandler struct {
	bookService *services.BookService
}

func NewBookHandler(bookService *services.BookService) *BookHandler {
	return &BookHandler{bookService: bookService}
}

func (h *BookHandler) ListBooks(c *gin.Context) {
	var query dto.BookListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid query parameters", err)
		return
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	books, total, err := h.bookService.ListBooks(query.Page, query.PageSize, query.Keyword, query.CategoryID, query.SortBy)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch books", err)
		return
	}

	bookResponses := make([]dto.BookResponse, len(books))
	for i, book := range books {
		bookResponses[i] = dto.BookResponse{
			ID:          book.ID,
			Title:       book.Title,
			Author:      book.Author,
			ISBN:        book.ISBN,
			Publisher:   book.Publisher,
			PublishDate: book.PublishDate,
			Pages:       book.Pages,
			Price:       book.Price,
			Stock:       book.Stock,
			Description: book.Description,
			Cover:       book.Cover,
		}
	}

	utils.SendPaginatedResponse(c, http.StatusOK, "Books retrieved successfully", bookResponses, query.Page, query.PageSize, total)
}

func (h *BookHandler) GetBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid book ID", err)
		return
	}

	book, err := h.bookService.GetByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Book not found", err)
		return
	}

	c.JSON(http.StatusOK, dto.BookResponse{
		ID:          book.ID,
		Title:       book.Title,
		Author:      book.Author,
		ISBN:        book.ISBN,
		Publisher:   book.Publisher,
		PublishDate: book.PublishDate,
		Pages:       book.Pages,
		Price:       book.Price,
		Stock:       book.Stock,
		Description: book.Description,
		Cover:       book.Cover,
	})
}

func (h *BookHandler) CreateBook(c *gin.Context) {
	var req dto.BookCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	book := &models.Book{
		Title:       req.Title,
		Author:      req.Author,
		ISBN:        req.ISBN,
		Publisher:   req.Publisher,
		PublishDate: req.PublishDate,
		Pages:       req.Pages,
		Price:       req.Price,
		Stock:       req.Stock,
		Description: req.Description,
		Cover:       req.Cover,
	}

	if err := h.bookService.Create(book, req.CategoryIDs); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create book", err)
		return
	}

	c.JSON(http.StatusCreated, dto.BookResponse{
		ID:          book.ID,
		Title:       book.Title,
		Author:      book.Author,
		ISBN:        book.ISBN,
		Publisher:   book.Publisher,
		PublishDate: book.PublishDate,
		Pages:       book.Pages,
		Price:       book.Price,
		Stock:       book.Stock,
		Description: book.Description,
		Cover:       book.Cover,
	})
}

func (h *BookHandler) UpdateBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid book ID", err)
		return
	}

	var req dto.BookUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	book := &models.Book{
		Title:       req.Title,
		Author:      req.Author,
		ISBN:        req.ISBN,
		Publisher:   req.Publisher,
		PublishDate: req.PublishDate,
		Pages:       req.Pages,
		Price:       req.Price,
		Stock:       req.Stock,
		Description: req.Description,
		Cover:       req.Cover,
	}

	if err := h.bookService.Update(uint(id), book, req.CategoryIDs); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update book", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book updated successfully"})
}

func (h *BookHandler) DeleteBook(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid book ID", err)
		return
	}

	if err := h.bookService.Delete(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete book", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book deleted successfully"})
}
