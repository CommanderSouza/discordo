//go:build !linux

package desktop

import "errors"

func Managed() bool { return false }

func Run([]string) error { return errors.New("Discordo desktop is available on Linux") }

func Start() (*Session, error) { return nil, Run(nil) }
