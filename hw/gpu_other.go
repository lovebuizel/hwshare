//go:build !windows && !darwin

package hw

func collectGPUs() []string {
	return nil
}
