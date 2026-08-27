package refinery

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"oilseed/internal/model"
)

type Validator struct {
	maxCaustic int
	maxBleach int
}

func NewValidator(maxCaustic, maxBleach int) (*Validator, error) {
	if maxCaustic <= 0 || maxBleach <= 0 {
		return nil, errors.New("refinery limits must be positive")
	}
	return &Validator{maxCaustic: maxCaustic, maxBleach: maxBleach}, nil
}

func (v *Validator) Validate(recipe model.Recipe) error {
	if err := recipe.Validate(); err != nil {
		return err
	}
	if recipe.CausticPPM > v.maxCaustic {
		return fmt.Errorf("caustic dosage %d exceeds %d", recipe.CausticPPM, v.maxCaustic)
	}
	if recipe.BleachPPM > v.maxBleach {
		return fmt.Errorf("bleach dosage %d exceeds %d", recipe.BleachPPM, v.maxBleach)
	}
	return nil
}

func (v *Validator) Decode(reader io.Reader) (model.Recipe, error) {
	decoder := json.NewDecoder(io.LimitReader(reader, 1024*1024))
	decoder.DisallowUnknownFields()
	var recipe model.Recipe
	if err := decoder.Decode(&recipe); err != nil {
		return model.Recipe{}, fmt.Errorf("decode recipe: %w", err)
	}
	if err := v.Validate(recipe); err != nil {
		return model.Recipe{}, err
	}
	return recipe, nil
}

func (v *Validator) Limits() (int, int) {
	return v.maxCaustic, v.maxBleach
}
