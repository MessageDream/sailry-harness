package native

import "testing"

func TestModuleBrowserRequiresActiveHost(t *testing.T) {
	for _, app := range []*App{nil, NewPreview(Assemble())} {
		if render, close := NewModuleBrowser(app); render != nil || close != nil {
			t.Fatal("offered an embedded browser without a native module host")
		}
	}
}
