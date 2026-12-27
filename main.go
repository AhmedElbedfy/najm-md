// Najm is a fast, offline Markdown viewer and editor for Windows. See README.md and
// AGENTS.md.
package main

import (
	"embed"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/AhmedElbedfy/najm-md/internal/activity"
	"github.com/AhmedElbedfy/najm-md/internal/appdata"
	"github.com/AhmedElbedfy/najm-md/internal/shell"
	"github.com/AhmedElbedfy/najm-md/internal/viewer"
	"github.com/AhmedElbedfy/najm-md/internal/winsetup"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

// host connects the viewer to Wails.
type host struct {
	app *application.App
	win *application.WebviewWindow
}

func (h *host) Emit(name string, data any) { h.app.Event.Emit(name, data) }
func (h *host) OpenURL(u string) error     { return h.app.Browser.OpenURL(u) }
func (h *host) Focus() {
	if h.win != nil {
		h.win.Restore()
		h.win.Show()
		h.win.Focus()
	}
}
func (h *host) PickFiles() ([]string, error) {
	return h.app.Dialog.OpenFile().
		SetTitle("Open Markdown").
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("Markdown (*.md, *.markdown, *.md.enc)", "*.md;*.markdown;*.md.enc").
		AttachToWindow(h.win).
		PromptForMultipleSelection()
}
func (h *host) PickFolder(start string) (string, error) {
	d := h.app.Dialog.OpenFile().
		SetTitle("Choose your workspace folder").
		CanChooseFiles(false).
		CanChooseDirectories(true).
		CanCreateDirectories(true).
		AttachToWindow(h.win)
	if start != "" {
		d.SetDirectory(start)
	}
	return d.PromptForSingleSelection()
}
func (h *host) Quit() { h.app.Quit() }

func main() {
	started := time.Now()

	cfg, err := os.UserConfigDir()
	if err != nil {
		log.Fatal("no user config folder")
	}
	dataDir := filepath.Join(cfg, "Najm")

	logDir, _ := activity.DefaultDir()
	act, err := activity.New(logDir)
	if err != nil {
		act = nil // keep working without a log
	}
	if !winsetup.HasWebView2() {
		act.Add("no_webview2", "", "")
		winsetup.Warn(winsetup.NoWebView2)
		os.Exit(1)
	}
	if old, err := winsetup.DropPortableOpenWith(); err != nil {
		act.Add("open_with_cleanup_failed", "", err.Error())
	} else if old != "" {
		act.Add("open_with_cleanup", "", "removed this user's entries for "+old)
	}
	key, err := shell.InstanceKey(dataDir)
	if err != nil {
		log.Fatal("could not create the single-instance key")
	}

	dist, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}

	data, err := appdata.Open(dataDir)
	if err != nil {
		data = nil // read and save still work, without history, trash or workspace
		act.Add("data_folder_failed", dataDir, err.Error())
	}
	core := viewer.New(nil, act, started, data)
	h := &host{}

	app := application.New(application.Options{
		Name:        "Najm",
		Description: "Fast, offline Markdown viewer and editor",
		Icon:        appIcon,
		Services:    []application.Service{application.NewService(viewer.NewAPI(core))},
		Assets: application.AssetOptions{
			Handler:        application.BundledAssetFileServer(dist),
			Middleware:     shell.Headers,
			DisableLogging: true,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:      "io.github.ahmedelbedfy.najm",
			EncryptionKey: key,
			OnSecondInstanceLaunch: func(d application.SecondInstanceData) {
				args := d.Args
				if len(args) > 0 {
					args = args[1:] // program name
				}
				core.OpenPaths(shell.LaunchPaths(args, d.WorkingDir), "second-launch")
				h.Focus()
			},
		},
		Windows: application.WindowsOptions{
			// Windows was locked or goes to sleep: open locked files lock too.
			WndProcInterceptor: func(_ uintptr, msg uint32, wParam, _ uintptr) (uintptr, bool) {
				if why := shell.LockReason(msg, wParam); why != "" {
					go core.AutoLock(why) // not here: the page answers through this same loop
				}
				return 0, false
			},
			// WebView2 profile kept with Najm's data, not next to the exe.
			WebviewUserDataPath: filepath.Join(dataDir, "WebView2"),
			// No background networking from the browser engine itself.
			AdditionalBrowserArgs: []string{
				"--disable-background-networking",
				"--disable-component-update",
				"--disable-domain-reliability",
				"--disable-sync",
				"--no-pings",
				// The page's own address (wails.localhost) is answered inside
				// the app, but the engine still opened an idle connection to
				// port 80 on this PC. No name resolves, so nothing connects.
				"--host-resolver-rules=\"MAP * ~NOTFOUND\"",
			},
		},
		OnShutdown: func() {
			core.CloseAll()
			act.Add("quit", "", "")
		},
	})
	h.app = app

	// The color of the Plain look's page, for the moment before it is drawn.
	page := application.NewRGB(255, 255, 255)
	if shell.DarkMode() {
		page = application.NewRGB(0, 0, 0)
	}
	deny := application.PermissionDeny
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "Najm",
		Width:            1200,
		Height:           820,
		MinWidth:         480,
		MinHeight:        360,
		URL:              "/",
		BackgroundColour: page,
		EnableFileDrop:   true,
		// DevTools stay off in release builds (built with -tags production).
		DefaultContextMenuDisabled: true,
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionMicrophone:    deny,
			application.PermissionCamera:        deny,
			application.PermissionGeolocation:   deny,
			application.PermissionNotifications: deny,
			application.PermissionClipboardRead: deny,
		},
		Windows: application.WindowsWindow{
			GeneralAutofillEnabled:  false,
			PasswordAutosaveEnabled: false,
		},
	})
	h.win = win
	core.SetHost(h)

	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		core.OpenPaths(e.Context().DroppedFiles(), "drop")
	})

	var watch sync.Once
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		watch.Do(func() {
			if err := shell.WatchSession(uintptr(win.NativeWindow())); err != nil {
				act.Add("session_watch_failed", "", err.Error())
			}
		})
	})

	// Closing with unsaved text asks first. When Windows itself ends Najm (a
	// silent update, a sign-out) nothing can ask: the text is already kept on
	// disk and offered the next time.
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !core.MayClose(time.Now()) {
			e.Cancel()
		}
	})

	core.Begin()
	wd, _ := os.Getwd()
	core.OpenPaths(shell.LaunchPaths(os.Args[1:], wd), "argument")

	act.Add("start", "", "Najm "+viewer.Version)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
