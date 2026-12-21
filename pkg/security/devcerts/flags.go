package devcerts

import "strings"

func ParseDNSNames(s string) []string {
	return strings.Split(s, ",")
}
