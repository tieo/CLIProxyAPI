package chat_completions

import (
	"context"
	"testing"

	"github.com/MoeForge/moego/ojson"
)

func TestAntigravityOpenAIResponseStripsInjectedPlaceholder(t *testing.T) {
	original := []byte(`{"model":"claude-opus-4-6-thinking","tools":[{"type":"function","function":{"name":"read","parameters":{"type":"object","properties":{"url":{"type":"string"}},"required":[],"additionalProperties":false}}}]}`)
	translated, err := ConvertOpenAIRequestToAntigravity("claude-opus-4-6-thinking", original, false)
	if err != nil {
		t.Fatal(err)
	}
	response := []byte(`{"response":{"candidates":[{"content":{"parts":[{"functionCall":{"name":"read","args":{"_":true,"url":"https://example.com"}}}]},"finishReason":"STOP"}],"modelVersion":"m","responseId":"r"}}`)
	want := `{"url":"https://example.com"}`

	nonStream := ConvertAntigravityResponseToOpenAINonStream(context.Background(), "m", original, translated, response, nil)
	if got := ojson.GetBytes(nonStream, "choices.0.message.tool_calls.0.function.arguments").String(); got != want {
		t.Fatalf("non-stream arguments = %s, want %s", got, want)
	}

	var param any
	got := ""
	for _, chunk := range ConvertAntigravityResponseToOpenAI(context.Background(), "m", original, translated, response, &param) {
		got += ojson.GetBytes(chunk, "choices.0.delta.tool_calls.0.function.arguments").String()
	}
	if got != want {
		t.Fatalf("stream arguments = %s, want %s", got, want)
	}
}
