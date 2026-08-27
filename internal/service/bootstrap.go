package service

import (
	"errors"
	"time"

	"oilseed/internal/flake"
	"oilseed/internal/interlock"
	"oilseed/internal/model"
	"oilseed/internal/refinery"
)

func (a *App) bootstrap() error {
	if err := a.FlakeRegistry.Register("lot-A", "north-silo", 1000); err != nil {
		return err
	}
	segments := []struct {
		from string
		to string
		valve string
	}{
		{from: "extractor", to: "miscella-tank", valve: "MV-101"},
		{from: "miscella-tank", to: "evaporator-1", valve: "MV-102"},
		{from: "evaporator-1", to: "evaporator-2", valve: "MV-103"},
	}
	a.defaultSegments = make([]model.Segment, 0, len(segments))
	for _, item := range segments {
		segment, err := model.NewSegment(item.from, item.to, item.valve, "oilseed-default")
		if err != nil {
			return err
		}
		a.defaultSegments = append(a.defaultSegments, segment)
	}
	stages := []model.StageSpec{
		{Name: "evaporator-1", TemperatureC: 92, PressureKPa: 145, Load: 900},
		{Name: "evaporator-2", TemperatureC: 118, PressureKPa: 185, Load: 600},
		{Name: "stripper", TemperatureC: 136, PressureKPa: 210, Load: 300},
	}
	for _, stage := range stages {
		if err := a.StageRegistry.Register(stage); err != nil {
			return err
		}
	}
	if err := a.DewPoints.Record(interlock.DewPointProof{Condenser: "primary-condenser", MeasuredC: 18, MaximumC: 25, CapturedAt: a.now()}); err != nil {
		return err
	}
	recipe, err := model.NewRecipe("standard-degumming", 1800, 1200, 600)
	if err != nil {
		return err
	}
	if err := a.Recipes.Put(recipe); err != nil {
		return err
	}
	caustic, bleach := a.RecipeValidator.Limits()
	if caustic < recipe.CausticPPM || bleach < recipe.BleachPPM {
		return errors.New("default recipe exceeds refinery limits")
	}
	if len(a.StageRegistry.List()) != len(stages) {
		return errors.New("evaporator stages did not register")
	}
	if _, exists := a.Recipes.Get(recipe.ID); !exists {
		return errors.New("default refinery recipe did not register")
	}
	a.defaultRecipeID = recipe.ID
	a.Metrics.Timers(0, 0, time.Now())
	return nil
}

func stageMass(registry *flake.Registry) int64 {
	lot, exists := registry.Get("lot-A")
	if !exists {
		return 0
	}
	return lot.PlannedMass
}

func recipeNames(book *refinery.RecipeBook) []string {
	values := book.List()
	result := make([]string, 0, len(values))
	for _, recipe := range values {
		result = append(result, recipe.Name)
	}
	return result
}
