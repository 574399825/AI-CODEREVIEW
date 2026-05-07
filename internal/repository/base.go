package repository

import (
	"gorm.io/gorm"

	"github.com/ai-codereview/pro/pkg/database"
)

func DB() *gorm.DB {
	return database.GetDB()
}

type PageQuery struct {
	Page     int
	PageSize int
}

func (q PageQuery) Offset() int {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}
	return (q.Page - 1) * q.PageSize
}

func (q PageQuery) Limit() int {
	if q.PageSize <= 0 {
		return 20
	}
	if q.PageSize > 200 {
		return 200
	}
	return q.PageSize
}
