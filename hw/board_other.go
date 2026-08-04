//go:build !windows && !darwin

package hw

func collectBoard() string {
	return "—"
}
