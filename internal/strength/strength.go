package strength

import (
	"math"
	"strings"
	"unicode"
)

// Result is a rough estimate, not a promise. Nothing here is stored or sent.
type Result struct {
	Score int    `json:"score"` // 0..4
	Label string `json:"label"`
	Bits  int    `json:"bits"`
	Hint  string `json:"hint"`
}

var common = []string{
	"password", "123456", "12345678", "qwerty", "abc123", "111111", "iloveyou",
	"admin", "welcome", "monkey", "dragon", "letmein", "football", "baseball",
	"sunshine", "master", "hello", "freedom", "whatever", "trustno1", "zelock",
}

var sequences = []string{
	"abcdefghijklmnopqrstuvwxyz", "0123456789", "qwertyuiop", "asdfghjkl", "zxcvbnm",
}

func Check(pw string) Result {
	if pw == "" {
		return Result{}
	}
	runes := []rune(pw)
	n := len(runes)

	var lower, upper, digit, symbol, other bool
	uniq := make(map[rune]bool, n)
	for _, r := range runes {
		uniq[r] = true
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		case r < 128:
			symbol = true
		default:
			other = true
		}
	}
	pool := 0
	if lower {
		pool += 26
	}
	if upper {
		pool += 26
	}
	if digit {
		pool += 10
	}
	if symbol {
		pool += 33
	}
	if other {
		pool += 100
	}
	if pool == 0 {
		pool = 26
	}

	bits := float64(n) * math.Log2(float64(pool))
	low := strings.ToLower(pw)

	for _, c := range common {
		if strings.Contains(low, c) {
			bits *= 0.45
			break
		}
	}
	if isSequence(low) {
		bits *= 0.5
	}
	if float64(len(uniq))/float64(n) < 0.5 {
		bits *= 0.6
	}
	if n < 8 {
		bits = math.Min(bits, 24)
	}

	r := Result{Bits: int(bits)}
	switch {
	case bits < 28:
		r.Score, r.Label, r.Hint = 0, "Very weak", "Use at least 12 characters."
	case bits < 40:
		r.Score, r.Label, r.Hint = 1, "Weak", "Add words, numbers and symbols."
	case bits < 60:
		r.Score, r.Label, r.Hint = 2, "Fair", "Longer is better. Try a four-word phrase."
	case bits < 80:
		r.Score, r.Label = 3, "Strong"
	default:
		r.Score, r.Label = 4, "Excellent"
	}
	return r
}

func isSequence(s string) bool {
	if len(s) < 4 {
		return false
	}
	for _, seq := range sequences {
		if strings.Contains(seq, s) || strings.Contains(reverse(seq), s) {
			return true
		}
	}
	return false
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}
