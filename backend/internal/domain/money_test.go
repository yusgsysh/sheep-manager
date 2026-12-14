package domain

import "testing"

func TestParseAndFormatMoney(t *testing.T) {
	cases := []struct {
		in   string
		cent int64
		out  string
	}{
		{"0", 0, "0.00"},
		{"12", 1200, "12.00"},
		{"12.3", 1230, "12.30"},
		{"12.34", 1234, "12.34"},
		{"-0.01", -1, "-0.01"},
		{" 1000.00 ", 100000, "1000.00"},
	}
	for _, tc := range cases {
		got, err := ParseMoney(tc.in)
		if err != nil {
			t.Fatalf("ParseMoney(%q): %v", tc.in, err)
		}
		if int64(got) != tc.cent || got.Format() != tc.out {
			t.Fatalf("ParseMoney(%q) = %d/%s, want %d/%s", tc.in, got, got.Format(), tc.cent, tc.out)
		}
	}
	for _, bad := range []string{"", "1.234", "abc", "1.2.3", "1e3", "--1"} {
		if _, err := ParseMoney(bad); err == nil {
			t.Errorf("ParseMoney(%q) should fail", bad)
		}
	}
}

func TestParseQuantity(t *testing.T) {
	got, err := ParseQuantity("12.345")
	if err != nil || got != 12345 || FormatQuantity(got) != "12.345" {
		t.Fatalf("quantity = %d %v", got, err)
	}
	if got, err := ParseQuantity("10"); err != nil || FormatQuantity(got) != "10" {
		t.Fatalf("quantity = %d %v", got, err)
	}
	if _, err := ParseQuantity("1.2345"); err == nil {
		t.Fatal("4 decimal places should fail")
	}
}

func TestRatioAndPercentAreExact(t *testing.T) {
	if got := PercentDecimal(1, 3); got != "33.33" {
		t.Fatalf("1/3 percent = %s", got)
	}
	if got := PercentDecimal(2, 3); got != "66.67" {
		t.Fatalf("2/3 percent = %s", got)
	}
	if got := PercentDecimal(100, 0); got != "0.00" {
		t.Fatalf("zero denominator = %s", got)
	}
	if got := RatioDecimal(1000, 3, 2); got != "333.33" {
		t.Fatalf("1000/3 = %s", got)
	}
	if got := RatioDecimal(-1, 3, 2); got != "-0.33" {
		t.Fatalf("-1/3 = %s", got)
	}
	// Large totals must not overflow int64 intermediate multiplication.
	big := int64(9_000_000_000_000)
	if got := PercentDecimal(big, big); got != "100.00" {
		t.Fatalf("big percent = %s", got)
	}
}

func TestSplitEvenKeepsCentTotal(t *testing.T) {
	parts, err := SplitEven(100, 3)
	if err != nil {
		t.Fatal(err)
	}
	if parts[0] != 34 || parts[1] != 33 || parts[2] != 33 {
		t.Fatalf("split = %v", parts)
	}
	if _, err := SplitEven(100, 0); err == nil {
		t.Fatal("zero split should fail")
	}
}

func TestRatePerUnitAndMoneyPerCount(t *testing.T) {
	if got := RatePerUnit(10000, 50000); got != "2.00" {
		t.Fatalf("100 yuan / 50 jin = %s, want 2.00", got)
	}
	if got := RatePerUnit(12345, 0); got != "0.00" {
		t.Fatalf("zero quantity = %s", got)
	}
	if got := MoneyPerCount(10000, 4); got != "25.00" {
		t.Fatalf("100 yuan / 4 sheep = %s", got)
	}
	if got := MoneyPerCount(10000, 0); got != "0.00" {
		t.Fatalf("zero sheep = %s", got)
	}
}
