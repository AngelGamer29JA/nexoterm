package main

import (
	"github.com/gogpu/gogpu"
	gc "github.com/gogpu/gpucontext"
)

// window is what the desktop needs from the native window. *gogpu.App
// implements it; tests use a window that only records the calls.
type window interface {
	RequestRedraw()
	SetCursor(gc.CursorShape)
	ClipboardRead() (string, error)
	ClipboardWrite(string) error
	ShowOpenFileDialog(gogpu.FileDialogOptions) ([]string, error)
	ShowSaveFileDialog(gogpu.FileDialogOptions) (string, error)
	ScaleFactor() float64
	IsMaximized() bool
	Minimize()
	Maximize()
	Close()
}
