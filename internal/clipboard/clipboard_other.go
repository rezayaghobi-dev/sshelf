//go:build !linux && !darwin

package clipboard

func writeAll(string) error { return ErrUnavailable }
