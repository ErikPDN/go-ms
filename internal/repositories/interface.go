package repositories

import "github.com/ErikPDN/go-categories-msvc/internal/entitites"

type ICategoryRepository interface {
	Save(category *entitites.Category) error
	List() ([]*entitites.Category, error)
}
