package prediction

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	settleCommand     = "settle"       // settle [<amount>|all] [from|to] [@member]
	settledCommand    = "lunas"        // short for "settle all"
	settlementHeading = "*SETTLEMENT*" // opens every settlement confirmation

	// minPlainAmount is the smallest amount accepted without a unit: "settle 150" surely means 150rb, but must not be guessed.
	minPlainAmount = 1000
	maxAmountDigit = 13
)

var (
	settleAllWords      = []string{"all", "semua"}
	settleReceivedWords = []string{"from", "dari"}
	settlePaidWords     = []string{"to", "ke"}

	settlementDeleteWords = []string{"delete", "hapus", "batal", "batalkan", "cancel", "remove"}
	settlementObjectWords = []string{"it", "this", "ini"}
	settlementChangeWords = []string{"change", "update", "ubah", "ganti", "actually", "jadi", "amount", "to", "ke"}

	// moneyPattern is a whole amount: 150rb, Rp 150.000, 1,5 jt, 150000
	moneyPattern = regexp.MustCompile(`^(?:(?:rp|idr)\.?\s*)?(\d+(?:[.,]\d+)*)\s*(k|rb|ribu|jt|juta)?$`)
	// leadingMoneyPattern splits an amount from what follows it
	leadingMoneyPattern = regexp.MustCompile(`^((?:(?:rp|idr)\.?\s*)?\d[\d.,]*(?:\s*(?:k|rb|ribu|jt|juta))?)(?:\s+(.*))?$`)
	// startsLikeMoney is anything the user meant as an amount, even one that cannot be read
	startsLikeMoney = regexp.MustCompile(`^(?:(?:rp|idr)\.?\s*)?\d`)
	// memberFirstPattern is "[from|to] @member <the rest>"
	memberFirstPattern = regexp.MustCompile(`^((?:from|dari|to|ke)\s+)?(@\S+)\s+(.+)$`)

	groupedDigits = regexp.MustCompile(`^\d{1,3}(?:[.,]\d{3})+$`)

	unitFactors = map[string]int64{"": 1, "k": 1_000, "rb": 1_000, "ribu": 1_000, "jt": 1_000_000, "juta": 1_000_000}
)

type (
	// SettleCommand is a settle message, read without AI.
	SettleCommand struct {
		IsShow     bool   // only show the balance
		IsAll      bool   // pay everything owed
		Amount     int64  // 0 when it cannot be read
		IsReceived bool   // the member paid the sender
		Member     string // as typed, without @; empty when not named
	}

	// SettlementChange is a reply to a settlement confirmation, read without AI.
	SettlementChange struct {
		IsDelete bool
		Amount   int64
	}
)

// ParseSettleCommand reads a settle message. ok is false for anything else, such as the expense "settle hotel bill 500rb": an amount or a member must follow "settle" directly.
func ParseSettleCommand(text string) (command SettleCommand, ok bool) {
	words := commandWords(text)
	if len(words) == 1 && words[0] == settledCommand {
		return SettleCommand{IsAll: true}, true
	}
	if len(words) == 0 || words[0] != settleCommand {
		return SettleCommand{}, false
	}
	if len(words) == 1 {
		return SettleCommand{IsShow: true}, true
	}

	// "@member <amount>" reads like "<amount> @member"
	rest := strings.Join(words[1:], " ")
	if match := memberFirstPattern.FindStringSubmatch(rest); match != nil {
		rest = match[3] + " " + match[1] + match[2]
	}

	// read the amount
	member := ""
	switch first, after, _ := strings.Cut(rest, " "); {
	case containsString(settleAllWords, first):
		command.IsAll = true
		member = after
	case startsLikeMoney.MatchString(rest):
		if match := leadingMoneyPattern.FindStringSubmatch(rest); match != nil {
			command.Amount, _ = parseMoney(match[1])
			member = match[2]
		}
	default:
		return SettleCommand{}, false
	}

	// read the member
	if direction, after, found := strings.Cut(member, " "); found {
		if containsString(settleReceivedWords, direction) {
			command.IsReceived = true
			member = after
		} else if containsString(settlePaidWords, direction) {
			member = after
		}
	}
	command.Member = strings.TrimSpace(strings.TrimPrefix(member, "@"))

	return command, true
}

// ParseSettlementChange reads a reply to a settlement confirmation: "delete", or a new amount such as "120rb" or "change to 120rb". ok is false when it is neither, so nothing is changed on a guess.
func ParseSettlementChange(text string) (change SettlementChange, ok bool) {
	words := commandWords(text)
	if len(words) == 0 {
		return SettlementChange{}, false
	}

	if containsString(settlementDeleteWords, words[0]) {
		isWhole := len(words) == 1 || (len(words) == 2 && containsString(settlementObjectWords, words[1]))
		return SettlementChange{IsDelete: isWhole}, isWhole
	}

	for len(words) > 1 && containsString(settlementChangeWords, words[0]) {
		words = words[1:]
	}
	amount, ok := parseMoney(strings.Join(words, " "))
	return SettlementChange{Amount: amount}, ok
}

// parseMoney reads an amount in rupiah from a message. ok is false when it is not exactly one amount, or too small to be meant without a unit.
func parseMoney(text string) (amount int64, ok bool) {
	amount, unit, ok := readMoney(text)
	if !ok || (unit == "" && amount < minPlainAmount) {
		return 0, false
	}
	return amount, true
}

// readMoney reads an amount in rupiah and the unit it was written with. ok is false when it is not exactly one amount above zero.
func readMoney(text string) (amount int64, unit string, ok bool) {
	match := moneyPattern.FindStringSubmatch(text)
	if match == nil {
		return 0, "", false
	}
	number, unit := match[1], match[2]

	// a separator marks thousands when every group after it has three digits, else one marks the decimals
	whole, decimals := number, ""
	if groupedDigits.MatchString(number) {
		whole = strings.NewReplacer(".", "", ",", "").Replace(number)
	} else if i := strings.LastIndexAny(number, ".,"); i >= 0 {
		whole, decimals = number[:i], number[i+1:]
	}

	factor := unitFactors[unit]
	if strings.ContainsAny(whole, ".,") || len(whole)+len(decimals) > maxAmountDigit || (decimals != "" && factor == 1) {
		return 0, "", false
	}

	// 1,5jt = 15 * 1.000.000 / 10
	digits, err := strconv.ParseInt(whole+decimals, 10, 64)
	if err != nil || digits > math.MaxInt64/factor {
		return 0, "", false
	}
	divisor := int64(1)
	for range decimals {
		divisor *= 10
	}
	if digits*factor%divisor != 0 {
		return 0, "", false
	}

	amount = digits * factor / divisor
	if amount == 0 {
		return 0, "", false
	}
	return amount, unit, true
}
