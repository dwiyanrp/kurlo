package script

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stormhop/kurlo/apps/desktop/internal/model"
)

func benchResponseBody(items int) string {
	var b strings.Builder
	b.WriteString(`{"items":[`)
	for i := 0; i < items; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%d,"name":"item-%d","active":true,"tags":["a","b","c"]}`, i, i)
	}
	b.WriteString(`]}`)
	return b.String()
}

func benchmarkScript(b *testing.B, response *model.HttpResponse, src string, hasResponse bool) {
	b.Helper()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := NewContext(nil, nil)
		ctx.Response = response
		var res model.ScriptResult
		if hasResponse {
			res = RunTests(src, ctx)
		} else {
			res = RunPreRequest(src, ctx)
		}
		if res.Error != "" {
			b.Fatalf("unexpected error: %s", res.Error)
		}
	}
}

func BenchmarkScript(b *testing.B) {
	body := benchResponseBody(1000)

	b.Run("PreludePMTest", func(b *testing.B) {
		response := &model.HttpResponse{StatusCode: 200, Body: `{"ok":true}`}
		benchmarkScript(b, response, `pm.test("status", function () { pm.response.to.have.status(200); });`, true)
	})

	b.Run("ResponseJSON100KB", func(b *testing.B) {
		response := &model.HttpResponse{StatusCode: 200, Body: body}
		benchmarkScript(b, response, `
const data = pm.response.json();
let active = 0;
for (const item of data.items) {
  if (item.active && item.name.startsWith("item-")) active++;
}
pm.test("items", function () { pm.expect(active).to.eql(data.items.length); });
`, true)
	})

	b.Run("ArithmeticLoop", func(b *testing.B) {
		benchmarkScript(b, nil, `
let sum = 0;
for (let i = 0; i < 100000; i++) sum += i % 7;
pm.variables.set("sum", String(sum));
`, false)
	})

	b.Run("StringRegex", func(b *testing.B) {
		benchmarkScript(b, nil, `
let text = "kurlo-script-benchmark";
for (let i = 0; i < 500; i++) {
  text = text.replace(/[aeiou]/g, (m) => m.toUpperCase()).split("-").reverse().join("_");
  if (text.length > 200) text = text.slice(0, 80);
}
pm.variables.set("text", text);
`, false)
	})

	b.Run("JSONParseStringify", func(b *testing.B) {
		benchmarkScript(b, nil, `
let total = 0;
for (let i = 0; i < 200; i++) {
  const parsed = JSON.parse('{"a":1,"b":[1,2,3],"c":{"d":"value"}}');
  total += JSON.stringify(parsed).length;
}
pm.variables.set("total", String(total));
`, false)
	})
}
