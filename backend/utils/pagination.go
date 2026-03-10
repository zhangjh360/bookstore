package utils

import (
	"math"

	"github.com/gin-gonic/gin"
)

type Pagination struct {
	Page      int   `json:"page"`
	PageSize  int   `json:"page_size"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"total_page"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

func GetPagination(c *gin.Context) (page, pageSize int) {
	page = 1
	pageSize = 10

	if p := c.Query("page"); p != "" {
		if num := parseInt(p); num > 0 {
			page = num
		}
	}

	if ps := c.Query("page_size"); ps != "" {
		if num := parseInt(ps); num > 0 && num <= 100 {
			pageSize = num
		}
	}

	return page, pageSize
}

func BuildPagination(page, pageSize int, total int64) Pagination {
	totalPage := int(math.Ceil(float64(total) / float64(pageSize)))
	if totalPage == 0 {
		totalPage = 1
	}

	return Pagination{
		Page:      page,
		PageSize:  pageSize,
		Total:     total,
		TotalPage: totalPage,
	}
}

func GetOffset(page, pageSize int) int {
	return (page - 1) * pageSize
}

func parseInt(s string) int {
	var num int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			num = num*10 + int(c-'0')
		} else {
			break
		}
	}
	return num
}
