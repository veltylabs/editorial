package ui

import (
	"github.com/veltylabs/editorial"
	"webtyp.com/icons/pencil"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/view"
)

// ID es la identidad de la pantalla: ruta del menú en el navegador.
const ID = "editorial"

// DefaultLabel es el nombre de la pantalla en el menú (clave en inglés, traducida).
const DefaultLabel lang.Text = "Editorial"

const descPosts lang.Text = "Posts of the website: write them, publish them and archive them."

// Screens declara las pantallas que este módulo ofrece al menú de la app.
//
// Ejemplo: screens := ui.Screens(caller)
func Screens(caller router.Caller) []view.Screen {
	return []view.Screen{{
		ID:         ID,
		Label:      DefaultLabel,
		Icon:       pencil.Ref.ID(),
		Permission: model.ResourceOf(&editorial.PostModel),
		Presenter:  editorial.NewView(caller, view.WithDescription(descPosts)),
	}}
}
