package jj

import (
	"strings"

	"github.com/carapace-sh/carapace"
)

// ActionWorkspaces completes workspace names as revset symbols (<name>@).
//
//	default@ (commit message)
func ActionWorkspaces() carapace.Action {
	return actionExecJJ("workspace", "list", "-T", `name ++ "\t" ++ target.description().first_line() ++ "\n"`)(func(output []byte) carapace.Action {
		lines := strings.Split(string(output), "\n")

		vals := make([]string, 0)
		for _, line := range lines {
			line = strings.TrimRight(line, "\r\n")
			if strings.TrimSpace(line) == "" {
				continue
			}
			name, desc, ok := strings.Cut(line, "\t")
			if !ok {
				continue
			}
			vals = append(vals, strings.TrimSpace(name)+"@", strings.TrimSpace(desc))
		}
		if len(vals) == 0 {
			return carapace.ActionValues()
		}
		return carapace.ActionValuesDescribed(vals...).Tag("workspaces")
	}).UidF(Uid("workspace"))
}
