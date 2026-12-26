package render

import (
	"bytes"
	"strings"
)

// FrontMatter holds the fields both apps understand. Values are plain text.
type FrontMatter struct {
	Title       string
	Type        string
	Vendor      string
	Tags        []string
	Owner       string
	Reviewed    string
	Sensitivity string
	Other       map[string]string // other simple "key: value" lines
}

const maxFrontMatterLines = 200

// ParseFrontMatter reads a simple YAML-style block between "---" lines at the
// very start of src. It understands "key: value", "key: [a, b]" and a list of
// "- item" lines after "key:". It returns the fields and the body without the
// block. It never runs code and ignores anything it doesn't understand.
func ParseFrontMatter(src []byte) (FrontMatter, []byte) {
	fm := FrontMatter{}
	s := string(bytes.TrimPrefix(src, []byte("\ufeff")))
	if !strings.HasPrefix(s, "---\n") && !strings.HasPrefix(s, "---\r\n") {
		return fm, src
	}
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	end := -1
	for i := 1; i < len(lines) && i <= maxFrontMatterLines; i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return fm, src
	}
	var listKey string
	set := func(k, v string) {
		v = unquote(v)
		switch k {
		case "title":
			fm.Title = v
		case "type":
			fm.Type = v
		case "vendor":
			fm.Vendor = v
		case "owner":
			fm.Owner = v
		case "reviewed":
			fm.Reviewed = v
		case "sensitivity":
			fm.Sensitivity = strings.ToLower(v)
		case "tags":
			if v != "" {
				fm.Tags = append(fm.Tags, v)
			}
		default:
			if fm.Other == nil {
				fm.Other = map[string]string{}
			}
			if len(fm.Other) < 50 && len(k) <= 64 {
				fm.Other[k] = v
			}
		}
	}
	for _, l := range lines[1:end] {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasPrefix(t, "- ") && listKey != "" {
			set(listKey, strings.TrimSpace(t[2:]))
			continue
		}
		k, v, ok := strings.Cut(t, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		listKey = ""
		switch {
		case v == "":
			listKey = k
		case strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]"):
			for _, item := range strings.Split(v[1:len(v)-1], ",") {
				if item = strings.TrimSpace(item); item != "" {
					set(k, item)
				}
			}
		default:
			set(k, v)
		}
	}
	body := strings.Join(lines[end+1:], "\n")
	return fm, []byte(body)
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1]
	}
	return v
}
