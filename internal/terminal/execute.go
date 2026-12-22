package terminal

import (
	"io"
	"os"
)

// Execute runs one repository tool invocation and renders its refusal on
// stdout as a failed frame with the problem; run writes its own success
// result, optionally through the renderer.
func Execute(label string, stdout io.Writer, run func(*Renderer) error) int {
	color := false
	if file, ok := stdout.(*os.File); ok {
		color = ColorEnabled(Environment(os.Environ()), Interactive(file))
	}
	renderer := NewRenderer(stdout, color)
	if err := run(renderer); err != nil {
		renderer.Title(label, "failed")
		renderer.Section("Problem")
		renderer.Text(err.Error())
		return 1
	}
	if renderer.Err() != nil {
		return 1
	}
	return 0
}
