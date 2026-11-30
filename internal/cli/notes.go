package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/ko-da-k/gh-relations/internal/graph"
)

// Notes writes what the tree cannot say for itself. It is written to stderr, so
// that a piped tree stays clean.
func Notes(w io.Writer, g *graph.Graph, opts graph.Options) {
	if g.Len() == 1 {
		fmt.Fprint(w, "No links found. GitHub reports a bare \"#14\" written in prose only from the side\n"+
			"that was referred to, so a reference this item wrote itself, with no closing keyword,\n"+
			"no task-list checkbox and no entry in the Relationships sidebar, does not appear here.\n")
		return
	}

	reasons := map[graph.StopReason]int{}
	partial := 0
	for _, n := range g.Nodes {
		if n.Stop != graph.StopNone {
			reasons[n.Stop]++
		}
		if n.PartialLinks {
			partial++
		}
	}

	if note := stopNote(reasons); note != "" {
		fmt.Fprintln(w, note)
	}
	if partial > 0 {
		fmt.Fprintf(w, "%d item(s) have more links than one page holds; only the first page was read.\n", partial)
	}
}

// stopOrder is the order the limits are named in, which is the order their
// flags are listed in.
var stopOrder = []graph.StopReason{graph.StopDepth, graph.StopScope, graph.StopMaxNodes}

// stopNote says how many items carry a "+" and which limit stopped each, or
// returns "" when none did. The count comes first and carries its noun, so that
// it cannot be read as an item number such as "#2".
func stopNote(reasons map[graph.StopReason]int) string {
	var parts []string
	total := 0
	for _, reason := range stopOrder {
		if count := reasons[reason]; count > 0 {
			parts = append(parts, fmt.Sprintf("%d hit --%s", count, reason))
			total += count
		}
	}
	if total == 0 {
		return ""
	}

	subject := fmt.Sprintf("%d items marked \"+\" were", total)
	if total == 1 {
		subject = "1 item marked \"+\" was"
	}
	object := "it"
	if len(parts) > 1 {
		object = "them"
	}
	return fmt.Sprintf("%s not expanded: %s. Raise %s to go further.", subject, strings.Join(parts, ", "), object)
}
