// Package ui draws the native microgel chamber with Ebitengine and debugui.
//
// The package keeps three layers apart. Session (session.go) holds the model
// state and never touches the graphics library. The files geometry.go,
// readout.go, controls.go and layout.go are pure functions over that state.
// The draw_*.go files paint with Ebitengine, panels.go builds the debugui
// widgets and game.go ties them to the window.
//
// Run opens the window. NewGame builds the same state without a window, which
// is how the tests drive it.
package ui
