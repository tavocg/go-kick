package localize

import (
	"bytes"
	"strings"
	"testing"
)

var benchmarkString string
var benchmarkLength int

// Setup is excluded. Writer cases reuse 4 KiB; WriterString includes the copy
// needed to retain a string independently of the buffer's next use.
func BenchmarkOutput(b *testing.B) {
	l, err := NewLocalizer(benchmarkBundles())
	if err != nil {
		b.Fatal(err)
	}
	tr := l.NewTranslator("es")
	translate := tr.Translate
	prepared := tr.Message("hello")
	for _, size := range []struct{ name, value string }{{"Short", "Ana"}, {"Long", strings.Repeat("x", 2048)}} {
		b.Run(size.name, func(b *testing.B) {
			data := struct{ Name string }{size.value}
			b.Run("MethodValue", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					benchmarkString = translate("hello", data)
				}
			})
			b.Run("Translator", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					benchmarkString = tr.Translate("hello", data)
				}
			})
			b.Run("Prepared", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					benchmarkString = prepared.Render(data)
				}
			})
			b.Run("Writer", func(b *testing.B) {
				var out bytes.Buffer
				out.Grow(4096)
				b.ReportAllocs()
				for b.Loop() {
					out.Reset()
					if err := tr.WriteTo(&out, "hello", data); err != nil {
						b.Fatal(err)
					}
					benchmarkLength = out.Len()
				}
			})
			b.Run("WriterString", func(b *testing.B) {
				var out bytes.Buffer
				out.Grow(4096)
				b.ReportAllocs()
				for b.Loop() {
					out.Reset()
					if err := tr.WriteTo(&out, "hello", data); err != nil {
						b.Fatal(err)
					}
					benchmarkString = out.String()
				}
			})
		})
	}
}
