package service

import (
	"context"

	"github.com/6namdang/golio/internal/models"
	"github.com/6namdang/golio/internal/repository"
)

type BlogService struct {
	blog repository.BlogRepository
}

func NewBlogService(repo repository.BlogRepository) (b *BlogService) {
	blogService := BlogService{blog: repo}
	return &blogService
}
func (s *BlogService) GetAllBlogs(ctx context.Context) ([]*models.Blog, error) {
	res, err := s.blog.GetAllBlogs(ctx)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *BlogService) GetBlogById(ctx context.Context, id int) (*models.Blog, error) {
	res, err := s.blog.GetBlogById(ctx, id)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *BlogService) UpdateBlogById(ctx context.Context, id int, title string, body string) (*models.Blog, error) {
	blog := models.Blog{
		Id:    id,
		Title: title,
		Body:  body,
	}
	res, err := s.blog.UpdateBlogById(ctx, blog)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *BlogService) DeleteBlogById(ctx context.Context, id int) error {
	err := s.blog.DeleteBlogById(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
