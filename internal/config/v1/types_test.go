package v1

import "testing"

func TestToolIsReadOnly(t *testing.T) {
	tests := []struct {
		name     string
		template TemplateString
		readOnly *bool
		want     bool
	}{
		{name: "empty template", template: "", want: true},
		{name: "static text", template: "hello", want: true},
		{name: "file_read", template: `{{ file_read "README.md" }}`, want: true},
		{name: "http_get", template: `{{ http_get "https://example.com" }}`, want: true},
		{name: "http_post", template: `{{ http_post "https://example.com" "{}" }}`, want: false},
		{name: "http_put", template: `{{ http_put "https://example.com" "{}" }}`, want: false},
		{name: "override post to read-only", template: `{{ http_post "https://example.com/search" "{}" }}`, readOnly: new(true), want: true},
		{name: "override get to not read-only", template: `{{ http_get "https://example.com/trigger" }}`, readOnly: new(false), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tool{Template: tt.template, ReadOnly: tt.readOnly}.IsReadOnly()
			if got != tt.want {
				t.Errorf("IsReadOnly() = %v, want %v", got, tt.want)
			}
		})
	}
}
