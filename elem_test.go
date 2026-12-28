package elem

import (
	"github.com/chasefleming/elem-go/attrs"
	"github.com/stretchr/testify/assert"
	"testing"
)

// MockStyleManager simulates the StyleManager for testing purposes.
type MockStyleManager struct{}

// GenerateCSS returns a fixed CSS string for testing.
func (m *MockStyleManager) GenerateCSS() string {
	return "body { background-color: #fff; }"
}

func TestRenderWithOptionsInjectsCSSIntoHead(t *testing.T) {
	// Setup a simple element that represents an HTML document structure
	e := &Element{
		Tag: "html",
		Children: []Node{
			&Element{Tag: "head"},
			&Element{Tag: "body"},
		},
	}

	// Use the MockStyleManager
	mockStyleManager := &MockStyleManager{}

	// Assuming RenderOptions expects a StyleManager interface, pass the mock
	opts := RenderOptions{
		StyleManager: mockStyleManager, // This should be adjusted to how your options are structured
	}
	htmlOutput := e.RenderWithOptions(opts)

	// Construct the expected HTML string with the CSS injected
	expectedHTML := "<!DOCTYPE html><html><head><style>body { background-color: #fff; }</style></head><body></body></html>"

	// Use testify's assert.Equal to check if the HTML output matches the expected HTML
	assert.Equal(t, expectedHTML, htmlOutput, "The generated HTML should include the CSS in the <head> section")
}

func TestRenderWithOptionsInjectsCSSIntoHeadWithAttributes(t *testing.T) {
	e := Html(nil,
		Head(attrs.Props{"lang": "en"}),
		Body(nil, Text("hi")),
	)
	opts := RenderOptions{StyleManager: &MockStyleManager{}}
	assert.Equal(t,
		"<!DOCTYPE html><html><head lang=\"en\"><style>body { background-color: #fff; }</style></head><body>hi</body></html>",
		e.RenderWithOptions(opts))
}

func TestRenderWithOptionsCreatesHeadInsideHtml(t *testing.T) {
	e := Html(attrs.Props{"lang": "en"}, Body(nil, Text("hi")))
	opts := RenderOptions{StyleManager: &MockStyleManager{}}
	assert.Equal(t,
		"<!DOCTYPE html><html lang=\"en\"><head><style>body { background-color: #fff; }</style></head><body>hi</body></html>",
		e.RenderWithOptions(opts))
}
