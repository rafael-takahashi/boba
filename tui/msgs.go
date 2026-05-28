package tui

import "github.com/rafael-takahashi/boba/food"

// Cross-view messages. View-local messages (foodSavedMsg, foodsLoadedMsg, …)
// stay in their own files.

type backToDashboardMsg struct{}
type backToFoodsMsg struct{}

// foodPickedMsg is emitted by Quick-Add step 1 once a food is selected.
// Wiring step 2 (grams entry) is left as follow-up work.
type foodPickedMsg struct {
	food food.Food
}

// foodDeleteRequestedMsg is emitted by the generic confirm modal when the user
// confirms deleting a food. Wire to store.DeleteFood + reload.
type foodDeleteRequestedMsg struct {
	id   int64
	name string
}

// openImportRequestedMsg is emitted from the food form on [o]. The root
// switches to the OFF Import view.
type openImportRequestedMsg struct{}

// importedFoodMsg is emitted by the OFF Import view when the user picks a
// product. Wire to populate the food form with these values.
type importedFoodMsg struct {
	food food.Food
}

// errMsg surfaces an async error to the status bar.
type errMsg struct {
	err error
}

// openModalMsg asks the root to present a modal. Used by views that need to
// pop a confirm/quick-add overlay without owning the modal lifecycle.
type openModalMsg struct {
	modal Modal
}
