// Command gensyso writes rsrc_windows_amd64.syso and rsrc_windows_arm64.syso
// at the repo root: the app's icon and a Markdown file's, the app manifest (per-monitor DPI,
// modern controls, never asks for administrator) and version details. Go
// links a .syso into the Windows build automatically. Run from the repo root
// after changing the icon, manifest or version:
//
//	go run ./internal/tools/gensyso
//
// It uses github.com/tc-hib/winres, the same library the Wails CLI uses.
// None of this code is part of najm.exe.
package main

import (
	"fmt"
	"os"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"

	"github.com/AhmedElbedfy/najm-md/internal/viewer"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	rs := winres.ResourceSet{}
	// Windows counts icons by their number's order: the app's is najm.exe,0
	// and a Markdown file's is najm.exe,1 (DefaultIcon in installer/najm.wxs
	// and register-open-with.ps1). Wails loads the app's by its number, 3.
	for id, name := range map[winres.ID]string{winres.RT_ICON: "icon.ico", winres.RT_ICON + 1: "file.ico"} {
		f, err := os.Open("build/windows/" + name)
		if err != nil {
			return err
		}
		ico, err := winres.LoadICO(f)
		f.Close()
		if err != nil {
			return err
		}
		if err := rs.SetIcon(id, ico); err != nil {
			return err
		}
	}
	m, err := os.ReadFile("build/windows/najm.exe.manifest")
	if err != nil {
		return err
	}
	am, err := winres.AppManifestFromXML(m)
	if err != nil {
		return err
	}
	rs.SetManifest(am)

	var v version.Info
	v.SetFileVersion(viewer.Version)
	v.SetProductVersion(viewer.Version)
	for k, val := range map[string]string{
		version.ProductName:      "Najm",
		version.FileDescription:  "Najm Markdown viewer",
		version.CompanyName:      "AhmedElbedfy",
		version.OriginalFilename: "najm.exe",
		version.InternalName:     "najm",
	} {
		if err := v.Set(0, k, val); err != nil {
			return err
		}
	}
	rs.SetVersionInfo(v)

	for arch, name := range map[winres.Arch]string{
		winres.ArchAMD64: "rsrc_windows_amd64.syso",
		winres.ArchARM64: "rsrc_windows_arm64.syso",
	} {
		out, err := os.Create(name)
		if err != nil {
			return err
		}
		if err := rs.WriteObject(out, arch); err != nil {
			out.Close()
			return err
		}
		if err := out.Close(); err != nil {
			return err
		}
	}
	return nil
}
