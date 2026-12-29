package common

import (
	"bytes"
	"strings"
	"testing"
)

// 覆盖摘要边界和异常编码, 只有超长文本在截断时按 rune 替换无效字节
//
// Check summary boundaries and malformed input, where only truncation replaces invalid bytes with runes
func TestSummaryBoundaries(t *testing.T) {
	full := strings.Repeat("😀", bodySummaryLimit)
	for _, tc := range []struct{ input, want string }{
		{"", ""},
		{full, full},
		{full + "例", full + "…"},
		{"\xff", "\xff"},
		{"\xff" + full, "�" + strings.Repeat("😀", bodySummaryLimit-1) + "…"},
		{"https://example.com/example", "<redacted-url>"},
	} {
		if got := summarizeBody([]byte(" \t" + tc.input + "\n")); got != tc.want {
			t.Errorf("summarizeBody = %q, want %q", got, tc.want)
		}
		if got := sanitizeDetail(tc.input); got != tc.want {
			t.Errorf("sanitizeDetail = %q, want %q", got, tc.want)
		}
	}
}

// 使用读取上限大小的响应, 测量摘要过程的分配量
//
// Measure summary allocations for a response at the read limit
func BenchmarkSummarizeBody(b *testing.B) {
	body := bytes.Repeat([]byte("x"), maxHTTPBodyBytes)
	b.ReportAllocs()
	for b.Loop() {
		summarizeBody(body)
	}
}
