package usecases

import (
	"github.com/ErikPDN/go-categories-msvc/internal/entitites"
	"github.com/ErikPDN/go-categories-msvc/internal/repositories"
)

type listCategoriesUseCase struct {
	repository repositories.ICategoryRepository
}

func NewListCategoriesUseCase(repository repositories.ICategoryRepository) *listCategoriesUseCase {
	return &listCategoriesUseCase{repository: repository}
}

func (u *listCategoriesUseCase) Execute() ([]*entitites.Category, error) {
	categories, err := u.repository.List()
	if err != nil {
		return nil, err
	}

	return categories, nil
}
