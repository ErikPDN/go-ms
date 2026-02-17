package repositories

import "github.com/ErikPDN/go-categories-msvc/internal/entitites"

type InMemoryCategoryRepository struct {
	db []*entitites.Category
}

func NewInMemoryCategoryRepository() *InMemoryCategoryRepository {
	return &InMemoryCategoryRepository{
		db: make([]*entitites.Category, 0),
	}
}

func (r *InMemoryCategoryRepository) Save(category *entitites.Category) error {
	r.db = append(r.db, category)

	return nil
}

func (r *InMemoryCategoryRepository) List() ([]*entitites.Category, error) {
	return r.db, nil
}
