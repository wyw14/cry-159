package refinery

import (
	"errors"
	"sort"
	"sync"

	"oilseed/internal/model"
)

type RecipeBook struct {
	mu sync.RWMutex
	recipes map[string]model.Recipe
	validator *Validator
}

func NewRecipeBook(validator *Validator) (*RecipeBook, error) {
	if validator == nil {
		return nil, errors.New("recipe validator is required")
	}
	return &RecipeBook{recipes: map[string]model.Recipe{}, validator: validator}, nil
}

func (b *RecipeBook) Put(recipe model.Recipe) error {
	if err := b.validator.Validate(recipe); err != nil {
		return err
	}
	b.mu.Lock()
	b.recipes[recipe.ID] = recipe
	b.mu.Unlock()
	return nil
}

func (b *RecipeBook) Get(id string) (model.Recipe, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	recipe, exists := b.recipes[id]
	return recipe, exists
}

func (b *RecipeBook) List() []model.Recipe {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make([]model.Recipe, 0, len(b.recipes))
	for _, recipe := range b.recipes {
		result = append(result, recipe)
	}
	sort.Slice(result, func(left, right int) bool {
		return result[left].Name < result[right].Name
	})
	return result
}
