package repository

import (
	"context"

	"github.com/6namdang/golio/internal/models"
)

type BlogRepository interface {
	GetAllBlogs(ctx context.Context) ([]*models.Blog, error)
	GetBlogById(ctx context.Context, id int) (*models.Blog, error)
	UpdateBlogById(ctx context.Context, blog models.Blog) (*models.Blog, error)
	DeleteBlogById(ctx context.Context, id int) error
}
