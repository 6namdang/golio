package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/6namdang/golio/internal/models"
)

type SQLiteBlogRepo struct {
	db *sql.DB
}

func NewSQLiteBlogRepo(connectionString string) (*SQLiteBlogRepo, error) {
	conn, err := sql.Open("sqlite3", connectionString)
	if err != nil {
		return nil, err
	}
	return &SQLiteBlogRepo{db: conn}, nil
}

func (r *SQLiteBlogRepo) GetAllBlogs(ctx context.Context) ([]*models.Blog, error) {
	query := "SELECT * FROM blogs"

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var blogs []*models.Blog
	for rows.Next() {
		var blog models.Blog
		err := rows.Scan(&blog.Id, &blog.Title, &blog.Body, &blog.Created_at)
		blogs = append(blogs, &blog)
		if err != nil {
			return nil, err
		}
	}
	return blogs, nil
}

func (r *SQLiteBlogRepo) GetBlogById(ctx context.Context, id int) (*models.Blog, error) {
	query := "SELECT * FROM blogs WHERE ID = ?"
	row := r.db.QueryRow(query, id)
	var blog models.Blog
	err := row.Scan(&blog.Id, &blog.Title, &blog.Body, &blog.Created_at)
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *SQLiteBlogRepo) UpdateBlogById(ctx context.Context, blog models.Blog) (*models.Blog, error) {
	query := "UPDATE blogs SET title = ?, body = ? WHERE id = ?"
	res, err := r.db.Exec(query, blog.Title, blog.Body, blog.Id)
	if err != nil {
		return nil, err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, errors.New("blog id not found")
	}
	return &blog, nil
}

func (r *SQLiteBlogRepo) DeleteBlogById(ctx context.Context, id int) error {
	query := "DELETE FROM blogs where id = ?"
	res, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	affectedRow, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affectedRow == 0 {
		return errors.New("blog not found")
	}
	if affectedRow >= 1 {
		return nil
	}
	return nil
}
