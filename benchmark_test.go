package persian

import "testing"

const (
	benchMixed  = "شماره حساب ۱۲۳۴۵۶۷۸۹۰ و مبلغ 1234567 ریال برای علي رضا"
	benchAmount = "1234567890"
)

func BenchmarkToPersianDigits(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = ToPersianDigits(benchMixed)
	}
}

func BenchmarkToEnglishDigits(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = ToEnglishDigits(benchMixed)
	}
}

func BenchmarkOnlyNumbers(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = OnlyNumbers(benchMixed)
	}
}

func BenchmarkNormalize(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = Normalize(benchMixed)
	}
}

func BenchmarkCurrency(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = Currency(benchAmount)
	}
}

func BenchmarkSwitchToPersianKey(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = SwitchToPersianKey("sghl o,fd ? o,fl llk,k")
	}
}

func BenchmarkFinglish(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = Finglish("برنامه نویسی به زبان فارسی")
	}
}

// sink keeps the compiler from optimizing the benchmarked calls away.
var sink string
