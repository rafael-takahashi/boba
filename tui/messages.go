package tui

import "github.com/rafael-takahashi/boba/domain"

// Cross-view messages. View-local messages (foodSavedMsg, foodsLoadedMsg, …)
// stay in their own files.

type backToDashboardMsg struct{}
type backFromImportMsg struct{}

// openFoodFormMsg opens the food form. original drives an edit (prefilled,
// saves via UpdateFood); seed drives an import (prefilled, saves via InsertFood).
// Both nil is a blank add. They are mutually exclusive.
type openFoodFormMsg struct {
	original *domain.Food
	seed     *domain.Food
}

type dismissFormMsg struct{}

type contentSizeMsg struct {
	width  int
	height int
}

type foodDeleteRequestedMsg struct {
	id   int64
	name string
}

type entryDeleteRequestedMsg struct {
	id int64
}

type openImportRequestedMsg struct{}

type openModalMsg struct {
	modal Modal
}
