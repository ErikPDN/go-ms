package usecases

import (
	"github.com/ErikPDN/go-categories-msvc/internal/entitites"
	"github.com/ErikPDN/go-categories-msvc/internal/repositories"
)

type createCategoryUseCase struct {
	repository repositories.ICategoryRepository
}

func NewCreateCategoryUseCase(repo repositories.ICategoryRepository) *createCategoryUseCase {
	return &createCategoryUseCase{repository: repo}
}

func (u *createCategoryUseCase) Execute(name string) error {
	category, err := entitites.NewCategory(name)

	if err != nil {
		return err
	}

	err = u.repository.Save(category)
	if err != nil {
		return err
	}

	return nil
}
