package domain

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// Money is an exact amount in cents (CNY). Financial calculations never use
// binary floating point: every amount is parsed, stored, summed and rendered as
// an integer number of cents.
type Money int64

// ParseMoney parses a decimal amount with at most two fractional digits into
// exact cents. Accepted forms: "1234", "1234.5", "1234.56", "-12.34".
func ParseMoney(raw string) (Money, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, fmt.Errorf("amount is required")
	}
	negative := false
	switch value[0] {
	case '-':
		negative = true
		value = value[1:]
	case '+':
		value = value[1:]
	}
	if value == "" {
		return 0, fmt.Errorf("invalid amount %q", raw)
	}
	whole, frac, hasDot := strings.Cut(value, ".")
	if hasDot && strings.Contains(frac, ".") {
		return 0, fmt.Errorf("invalid amount %q", raw)
	}
	if whole == "" {
		whole = "0"
	}
	for _, r := range whole {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid amount %q", raw)
		}
	}
	if len(frac) > 2 {
		return 0, fmt.Errorf("amount can have at most 2 decimal places")
	}
	for _, r := range frac {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid amount %q", raw)
		}
	}
	frac += strings.Repeat("0", 2-len(frac))
	wholeValue, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("amount is too large")
	}
	fracValue, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q", raw)
	}
	const maxWhole = (int64(^uint64(0)>>1) - 99) / 100
	if wholeValue > maxWhole {
		return 0, fmt.Errorf("amount is too large")
	}
	cents := wholeValue*100 + fracValue
	if negative {
		cents = -cents
	}
	return Money(cents), nil
}

// FormatMoney renders cents as a two-decimal string.
func (m Money) Format() string {
	return FormatCents(int64(m))
}

// FormatCents renders an integer number of cents as a two-decimal string.
func FormatCents(cents int64) string {
	negative := cents < 0
	if negative {
		cents = -cents
	}
	out := strconv.FormatInt(cents/100, 10) + "." + fmt.Sprintf("%02d", cents%100)
	if negative {
		out = "-" + out
	}
	return out
}

// Cents returns the raw integer cents.
func (m Money) Cents() int64 { return int64(m) }

// ParseQuantity parses a quantity with at most three fractional digits into
// exact thousandths (milli-units).
func ParseQuantity(raw string) (int64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, fmt.Errorf("quantity is required")
	}
	negative := false
	switch value[0] {
	case '-':
		negative = true
		value = value[1:]
	case '+':
		value = value[1:]
	}
	if value == "" {
		return 0, fmt.Errorf("invalid quantity %q", raw)
	}
	whole, frac, hasDot := strings.Cut(value, ".")
	if hasDot && strings.Contains(frac, ".") {
		return 0, fmt.Errorf("invalid quantity %q", raw)
	}
	if whole == "" {
		whole = "0"
	}
	for _, r := range whole {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid quantity %q", raw)
		}
	}
	if len(frac) > 3 {
		return 0, fmt.Errorf("quantity can have at most 3 decimal places")
	}
	for _, r := range frac {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid quantity %q", raw)
		}
	}
	frac += strings.Repeat("0", 3-len(frac))
	wholeValue, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("quantity is too large")
	}
	fracValue, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid quantity %q", raw)
	}
	const maxWhole = (int64(^uint64(0)>>1) - 999) / 1000
	if wholeValue > maxWhole {
		return 0, fmt.Errorf("quantity is too large")
	}
	milli := wholeValue*1000 + fracValue
	if negative {
		milli = -milli
	}
	return milli, nil
}

// FormatQuantity renders exact thousandths, trimming trailing zeros.
func FormatQuantity(milli int64) string {
	negative := milli < 0
	if negative {
		milli = -milli
	}
	whole := strconv.FormatInt(milli/1000, 10)
	frac := fmt.Sprintf("%03d", milli%1000)
	frac = strings.TrimRight(frac, "0")
	out := whole
	if frac != "" {
		out += "." + frac
	}
	if negative {
		out = "-" + out
	}
	return out
}

// RatioDecimal divides numerator by denominator and rounds half away from zero
// to the requested number of decimal places. It uses arbitrary precision
// integers so large financial totals cannot overflow. A zero denominator yields
// "0.00" style output, matching the caller's precision.
func RatioDecimal(numerator, denominator int64, decimals int) string {
	if denominator == 0 {
		return fixedZero(decimals)
	}
	num := big.NewInt(numerator)
	den := big.NewInt(denominator)
	negative := (num.Sign() < 0) != (den.Sign() < 0)
	num.Abs(num)
	den.Abs(den)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	num.Mul(num, scale)
	// Round half away from zero.
	denTwice := new(big.Int).Lsh(den, 1)
	remainder := new(big.Int)
	quotient, _ := new(big.Int).QuoRem(num, den, remainder)
	if remainder.Mul(remainder, big.NewInt(2)).Cmp(den) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	_ = denTwice
	digits := quotient.String()
	if decimals > 0 {
		if len(digits) <= decimals {
			digits = strings.Repeat("0", decimals-len(digits)+1) + digits
		}
		digits = digits[:len(digits)-decimals] + "." + digits[len(digits)-decimals:]
	}
	if negative && quotient.Sign() != 0 {
		digits = "-" + digits
	}
	return digits
}

// PercentDecimal returns numerator/denominator*100 rounded to two decimals.
func PercentDecimal(numerator, denominator int64) string {
	if denominator == 0 {
		return "0.00"
	}
	num := big.NewInt(numerator)
	num.Mul(num, big.NewInt(100))
	// RatioDecimal takes int64; compute directly with big.Int scaling instead.
	return ratioBig(num, big.NewInt(denominator), 2)
}

func ratioBig(num, den *big.Int, decimals int) string {
	if den.Sign() == 0 {
		return fixedZero(decimals)
	}
	negative := (num.Sign() < 0) != (den.Sign() < 0)
	n := new(big.Int).Abs(num)
	d := new(big.Int).Abs(den)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	n.Mul(n, scale)
	rem := new(big.Int)
	q, _ := new(big.Int).QuoRem(n, d, rem)
	rem.Mul(rem, big.NewInt(2))
	if rem.Cmp(d) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	digits := q.String()
	if decimals > 0 {
		if len(digits) <= decimals {
			digits = strings.Repeat("0", decimals-len(digits)+1) + digits
		}
		digits = digits[:len(digits)-decimals] + "." + digits[len(digits)-decimals:]
	}
	if negative && q.Sign() != 0 {
		digits = "-" + digits
	}
	return digits
}

func fixedZero(decimals int) string {
	if decimals <= 0 {
		return "0"
	}
	return "0." + strings.Repeat("0", decimals)
}

// RatePerUnit renders cents per one unit where quantityMilli is expressed in
// thousandths of a unit (jin, head, ...), rounded to two decimal yuan.
func RatePerUnit(cents, quantityMilli int64) string {
	if quantityMilli == 0 {
		return "0.00"
	}
	num := big.NewInt(cents)
	num.Mul(num, big.NewInt(10))
	return ratioBig(num, big.NewInt(quantityMilli), 2)
}

// MoneyPerCount divides total cents by a positive count and renders yuan.
func MoneyPerCount(cents, count int64) string {
	if count <= 0 {
		return "0.00"
	}
	den := new(big.Int).Mul(big.NewInt(count), big.NewInt(100))
	return ratioBig(big.NewInt(cents), den, 2)
}

// SplitEven splits total cents into n parts. The remainder cents are
// distributed one by one from the first part so the sum is always exact.
func SplitEven(total int64, n int) ([]int64, error) {
	if n <= 0 {
		return nil, fmt.Errorf("split count must be positive")
	}
	base := total / int64(n)
	rem := total % int64(n)
	parts := make([]int64, n)
	for i := range parts {
		parts[i] = base
		if int64(i) < rem {
			parts[i]++
		}
	}
	return parts, nil
}
