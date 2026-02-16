package utils

import (
	"fmt"
)

func DeletedText(input string) string {
	return fmt.Sprintf("<del>%s</del>", input)
}
