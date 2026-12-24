package prediction

import "strings"

// ParseAmount reads an amount typed into an amount field: 45000, 45.000, 45rb or 1,5jt. Unlike in a message, a small number without a unit means what it says.
func ParseAmount(text string) (amount int64, ok bool) {
	amount, _, ok = readMoney(strings.ToLower(strings.TrimSpace(text)))
	return amount, ok
}
