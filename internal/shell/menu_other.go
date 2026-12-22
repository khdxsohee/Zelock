//go:build !windows

package shell

import "errors"

func Install() error  { return errors.New("Explorer menu is Windows only") }
func Remove() error   { return nil }
func Installed() bool { return false }
