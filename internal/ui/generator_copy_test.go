package ui

import (
	"image"
	"testing"

	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

// TestCopyShortcutReachesThePageWhileAFieldHasFocus checks the Log Generator's order: its
// Ctrl+C filter, read before a focused text field's, gets the key.
func TestCopyShortcutReachesThePageWhileAFieldHasFocus(t *testing.T) {
	var router input.Router
	field := &widget.Editor{SingleLine: true}
	field.SetText("John Doe")
	theme := NewTheme()
	frame := func(read func(gtx layout.Context)) {
		ops := new(op.Ops)
		gtx := layout.Context{Ops: ops, Constraints: layout.Exact(image.Pt(400, 40)), Source: router.Source()}
		read(gtx)
		textField{editor: field}.Layout(gtx, theme)
		router.Frame(ops)
	}
	frame(func(gtx layout.Context) { gtx.Execute(key.FocusCmd{Tag: field}) })
	frame(func(layout.Context) {})
	if !router.Source().Focused(field) {
		t.Fatal("the field didn't take focus")
	}
	router.Queue(key.Event{Name: "C", Modifiers: key.ModShortcut, State: key.Press})
	isPressed := false
	frame(func(gtx layout.Context) {
		isPressed = copyShortcutPressed(gtx)
		editorChanged(gtx, field)
	})
	if !isPressed {
		t.Error("Ctrl+C went to the focused field, not the page")
	}
}
