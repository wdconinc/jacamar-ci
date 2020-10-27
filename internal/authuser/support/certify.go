package support

import (
	"fmt"
	"regexp"
)

// CheckUsername examines the provided username for validity based
// upon adduser(8) caveats. No username (empty string) will not
// be viewed as an error.
func CheckUsername(in string) error {
	v := regexp.MustCompile(`^([a-z0-9_]{0,31})$`)
	check := v.FindAllString(in, 1)
	if len(check) != 0 || in == "" {
		return nil
	}
	return fmt.Errorf("invalid username detected")
}
