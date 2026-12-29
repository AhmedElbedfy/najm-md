package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Licenses is the text behind "Licenses" in the How Najm works page, which
// also goes into the zip: Najm's own license, and those of everything that is
// inside najm.exe. Their terms ask for that. root is the repo root.
func Licenses(root string) ([]byte, error) {
	gpl, err := os.ReadFile(filepath.Join(root, "LICENSE"))
	if err != nil {
		return nil, err
	}
	page, err := os.ReadFile(filepath.Join(root, "frontend", "dist", "vendor", "LICENSES.txt"))
	if err != nil {
		return nil, err
	}
	libs, err := goLicenses(root)
	if err != nil {
		return nil, err
	}
	const line = "\n========================================================================\n"
	text := "Najm\nCopyright (C) 2026 Ahmed Khaled\n\n" +
		"Najm is free software under the GNU General Public License, version 3. It\n" +
		"comes with no warranty. The license follows, and after it the licenses of\n" +
		"the libraries inside Najm. The source is at\n" +
		"https://github.com/AhmedElbedfy/najm-md\n" +
		line + string(gpl) + libs + line + string(page)
	return []byte(strings.ReplaceAll(text, "\r\n", "\n")), nil
}

// fits are the kinds of license (MIT, BSD, ISC) that may go into a GPL-3.0 program, by a
// sentence each of them holds. Anything else stops the tool, for a person to read.
var fits = regexp.MustCompile(`Permission is hereby granted, free of charge|Permission to use, copy, modify, and/or distribute this software for any purpose with or without fee is hereby granted|Redistribution and use in source and binary forms`)

// goLicenses gives the licenses of Go and of every Go library that is linked
// into the Windows program.
func goLicenses(root string) (string, error) {
	cmd := exec.Command("go", "list", "-deps", "-tags", "production", "-json=Dir,Standard,Module", ".")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list: %w", err)
	}
	found := map[string]string{} // title -> text
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for {
		var p struct {
			Dir      string
			Standard bool
			Module   *struct{ Path, Version, Dir string }
		}
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return "", err
		}
		if p.Standard || p.Module == nil || strings.HasPrefix(p.Module.Path, "github.com/AhmedElbedfy/") {
			continue // Go itself comes below; the rest is Najm's own code
		}
		// A folder inside a library can have a license of its own.
		has := false
		for dir := p.Dir; ; dir = filepath.Dir(dir) {
			files, err := os.ReadDir(dir)
			if err != nil {
				return "", err
			}
			for _, f := range files {
				if n := strings.ToUpper(f.Name()); f.IsDir() || !strings.HasPrefix(n, "LICENSE") && !strings.HasPrefix(n, "LICENCE") && !strings.HasPrefix(n, "COPYING") && !strings.HasPrefix(n, "NOTICE") {
					continue
				}
				b, err := os.ReadFile(filepath.Join(dir, f.Name()))
				if err != nil {
					return "", err
				}
				sub, _ := filepath.Rel(p.Module.Dir, dir)
				found[strings.TrimSuffix(p.Module.Path+"/"+filepath.ToSlash(sub), "/.")+" "+p.Module.Version] = string(b)
				has = true
			}
			if dir == p.Module.Dir {
				break
			}
		}
		if !has {
			return "", fmt.Errorf("%s has no license file", p.Module.Path)
		}
	}
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(goroot)), "LICENSE"))
	if err != nil {
		return "", err
	}
	found["Go, its runtime and standard library"] = string(b)

	var titles []string
	for t := range found {
		titles = append(titles, t)
	}
	sort.Strings(titles)
	var s strings.Builder
	for _, t := range titles {
		if !fits.MatchString(strings.Join(strings.Fields(found[t]), " ")) {
			return "", fmt.Errorf("%s: read its license, it isn't one of the known ones", t)
		}
		fmt.Fprintf(&s, "\n%s\n%s\n\n%s\n", strings.Repeat("=", 72), t, strings.TrimSpace(found[t]))
	}
	return s.String(), nil
}
