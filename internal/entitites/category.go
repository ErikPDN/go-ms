package entitites

import (
	"fmt"
	"time"
)

type Category struct {
	ID       uint      `json:"id"`
	Name     string    `json:"name"`
	CreateAt time.Time `json:"create_at"`
	UpdateAt time.Time `json:"update_at"`
}

func NewCategory(name string) (*Category, error) {
	category := &Category{
		Name:     name,
		CreateAt: time.Now(),
		UpdateAt: time.Now(),
	}

	// Business logic validation
	isValid, err := category.isValid()
	if !isValid {
		return nil, err
	}

	return category, nil
}

func (c *Category) isValid() (bool, error) {
	if (len(c.Name) < 5) || (len(c.Name) > 100) {
		return false, fmt.Errorf("name must be greater than 5 and less than 100, got %d", len(c.Name))
	}
	return true, nil
}
