//go:build !linux

package privatetmp

func memoryBacked(string) bool { return true }

func memoryFolder() string { return "" }
