package tui

import "github.com/rafael-takahashi/boba/domain"

// Cross-view messages. View-local messages (foodSavedMsg, foodsLoadedMsg, …)
// stay in their own files.

type backToDashboardMsg struct{}
type backFromImportMsg struct{}

type openFoodFormMsg struct {
	original *domain.Food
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

type importedFoodMsg struct {
	food domain.Food
}

type openModalMsg struct {
	modal Modal
}
