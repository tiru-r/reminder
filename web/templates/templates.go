package templates

import "fmt"

// Helper function for sprintf functionality in templates
func Sprintf(format string, args ...interface{}) string {
	return fmt.Sprintf(format, args...)
}