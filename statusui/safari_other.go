//go:build !darwin || !cgo

package main

const safariAvailable = false

func watchSafari(bool) bool { return false }
