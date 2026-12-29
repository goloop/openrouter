package openrouter

import "testing"

// Calls that share an index and differ by id are separate calls; fragments of
// one call, which carry its id once or not at all, are still joined.
func TestStreamSeparatesCallsSharingAnIndex(t *testing.T) {
	calls, done, err := streamOf(t, []string{
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"a","function":{"name":"weather","arguments":"{\"city\":\"Kyiv\"}"}}]}}]}`, "",
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"b","function":{"name":"time","arguments":"{\"zone\":"}}]}}]}`, "",
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"UTC\"}"}}]}}]}`, "",
		`data: {"choices":[{"delta":{"tool_calls":[{"index":1,"id":"c","function":{"name":"news","arguments":""}}]}}]}`, "",
		`data: {"choices":[{"delta":{"tool_calls":[{"index":1,"id":"c","function":{"arguments":"{}"}}]}}]}`, "",
		`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`, "",
		`data: [DONE]`, "",
	})
	if err != nil || !done {
		t.Fatalf("done %v, error %v", done, err)
	}
	want := [][3]string{
		{"a", "weather", `{"city":"Kyiv"}`},
		{"b", "time", `{"zone":"UTC"}`},
		{"c", "news", `{}`},
	}
	if len(calls) != len(want) {
		t.Fatalf("%d calls, want %d: %+v", len(calls), len(want), calls)
	}
	for i, w := range want {
		if got := [3]string{calls[i].ID, calls[i].Name, string(calls[i].Input)}; got != w {
			t.Errorf("call %d: %v, want %v", i, got, w)
		}
	}
}
