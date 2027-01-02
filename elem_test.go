package elem

import (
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

func TestNilNodeRendering(t *testing.T) {
	var nilEl *Element

	cases := []struct {
		name string
		node Node
		want string
	}{
		{
			name: "nil child",
			node: Div(nil, nil),
			want: "<div></div>",
		},
		{
			name: "nil child between text nodes",
			node: Div(nil, Text("a"), nil, Text("b")),
			want: "<div>ab</div>",
		},
		{
			name: "conditional nil branch",
			node: Div(nil, If[Node](false, P(nil, Text("hidden")), nil)),
			want: "<div></div>",
		},
		{
			name: "typed nil Element child",
			node: Div(nil, nilEl),
			want: "<div></div>",
		},
		{
			name: "nil Element root",
			node: nilEl,
			want: "",
		},
		{
			name: "nil Script child",
			node: Script(nil, nil),
			want: "<script></script>",
		},
		{
			name: "nil Style child",
			node: Style(nil, nil),
			want: "<style></style>",
		},
		{
			name: "nil children in Fragment",
			node: Fragment(nil, P(nil, Text("ok")), nil),
			want: "<p>ok</p>",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.NotPanics(t, func() {
				assert.Equal(t, tc.want, tc.node.Render())
			})
		})
	}

	assert.NotPanics(t, func() {
		assert.Equal(t, "", nilEl.RenderWithOptions(RenderOptions{StyleManager: &MockStyleManager{}}))
	})
}
