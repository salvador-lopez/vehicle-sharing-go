package devcerts

import "strings"

func ParseDNSNames(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}
