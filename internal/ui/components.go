package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Simple reusable components

// NewLabeledEntry returns an Entry with placeholder label above it (stacked)
func NewLabeledEntry(placeholder string) *widget.Entry {
	e := widget.NewEntry()
	e.SetPlaceHolder(placeholder)
	return e
}

// NewFullWidthButton returns a button that will try to fill available width (use in containers)
func NewFullWidthButton(label string, tapped func()) *widget.Button {
	btn := widget.NewButton(label, tapped)
	// fyne buttons expand in boxes; we don't set explicit width here
	return btn
}

// WrapLabel creates a label with word wrap enabled
func WrapLabel(text string) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	return l
}

// MakeWindowMinSize applies a reasonable minimum size cross-platform
func MakeWindowMinSize(w fyne.Window) {
	w.Resize(fyne.NewSize(900, 600))
}
