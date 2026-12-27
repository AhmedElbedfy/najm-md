package workspace

import (
	"strings"
	"time"
)

// Template is a starting text for a new file.
type Template struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Hint string `json:"hint"`
	body string
}

// Templates are offered when making a new file. {title} and {date} are filled in.
var Templates = []Template{
	{"blank", "Blank", "Only a heading", "# {title}\n\n"},
	{"note", "Note", "Date, summary and next steps", "# {title}\n\n**Date:** {date}\n\n## Summary\n\n\n## Details\n\n\n## Next steps\n\n- [ ] \n"},
	{"runbook", "Runbook", "Steps, checks and a way back", "# {title}\n\n**Last reviewed:** {date}\n\n## When to use this\n\n\n## Before you start\n\n- [ ] Backup taken\n- [ ] Change window agreed\n\n## Steps\n\n1. \n\n```\n\n```\n\n## Check that it worked\n\n\n## Go back\n\n1. \n"},
}

// Body returns a template's text for a new file called title.
func Body(id, title string, now time.Time) []byte {
	b := Templates[0].body
	for _, t := range Templates {
		if t.ID == id {
			b = t.body
		}
	}
	return []byte(strings.NewReplacer("{title}", title, "{date}", now.Format("2006-01-02")).Replace(b))
}
