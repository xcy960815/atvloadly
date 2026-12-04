package manager

import (
	"strings"

	"github.com/gookit/event"
)

// registerOutputListener subscribes fn to the "output" event stream of em.
// PairManager, LoginManager and InstallManager each run one interactive
// plumesign subprocess and expose its live output the same way; this is the
// listener registration shared by all three.
func registerOutputListener(em *event.Manager, fn func(string)) {
	em.On("output", event.ListenerFunc(func(e event.Event) error {
		fn(e.Get("text").(string))
		return nil
	}))
}

// filterErrorLines returns only the lines of output that start with "error"
// (case-insensitive), joined back with newlines. LoginManager and
// InstallManager both summarize their captured output this way for error
// reporting.
func filterErrorLines(output string) string {
	if output == "" {
		return ""
	}
	var lines []string
	for _, l := range strings.Split(output, "\n") {
		if strings.HasPrefix(strings.ToLower(l), "error") {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}
