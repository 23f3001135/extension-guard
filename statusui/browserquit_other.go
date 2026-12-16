//go:build !darwin || !cgo

package main

const browserQuitAvailable = false

func watchBrowserQuit(bool) bool { return false }
