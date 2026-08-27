package api

import (
	"net/http"
	"strconv"

	"oilseed/internal/model"
	"oilseed/internal/service"
)

func (s *Server) RecipeUpload(writer http.ResponseWriter, request *http.Request) {
	if err := request.ParseMultipartForm(32 << 10); err != nil {
		writeError(writer, service.Invalid("multipart_invalid", err.Error()))
		return
	}
	if request.MultipartForm != nil {
		defer request.MultipartForm.RemoveAll()
	}
	if request.MultipartForm != nil && len(request.MultipartForm.File["recipe"]) > 0 {
		file, err := request.MultipartForm.File["recipe"][0].Open()
		if err != nil {
			writeError(writer, service.Invalid("recipe_file_open", err.Error()))
			return
		}
		defer file.Close()
		recipe, err := s.app.RecipeValidator.Decode(file)
		if err != nil {
			writeError(writer, service.Invalid("recipe_file_invalid", err.Error()))
			return
		}
		if err := s.app.Recipes.Put(recipe); err != nil {
			writeError(writer, service.Invalid("recipe_rejected", err.Error()))
			return
		}
		writeJSON(writer, http.StatusCreated, recipe)
		return
	}
	name := request.FormValue("name")
	if name == "" {
		writeError(writer, service.Invalid("recipe_name_required", "recipe name is required"))
		return
	}
	caustic, err := parsePositive(request.FormValue("caustic_ppm"), "caustic_ppm")
	if err != nil {
		writeError(writer, err)
		return
	}
	bleach, err := parsePositive(request.FormValue("bleach_ppm"), "bleach_ppm")
	if err != nil {
		writeError(writer, err)
		return
	}
	target, err := parsePositive(request.FormValue("target_acid_milli"), "target_acid_milli")
	if err != nil {
		writeError(writer, err)
		return
	}
	recipe, err := model.NewRecipe(name, caustic, bleach, target)
	if err != nil {
		writeError(writer, service.Invalid("recipe_invalid", err.Error()))
		return
	}
	if err := s.app.Recipes.Put(recipe); err != nil {
		writeError(writer, service.Invalid("recipe_rejected", err.Error()))
		return
	}
	writeJSON(writer, http.StatusCreated, recipe)
}

func parsePositive(value, field string) (int, error) {
	if value == "" {
		return 0, service.Invalid("recipe_field_required", field+" is required")
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, service.Invalid("recipe_field_invalid", field+" must be an integer")
	}
	if number <= 0 {
		return 0, service.Invalid("recipe_field_invalid", field+" must be positive")
	}
	return number, nil
}

