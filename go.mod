module github.com/AhmedElbedfy/najm-md

go 1.26.0

require (
	github.com/AhmedElbedfy/majarra-core v0.3.0
	github.com/tc-hib/winres v0.3.1
)

require (
	github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646 // indirect
	golang.org/x/image v0.45.0 // indirect
)

require (
	github.com/aymerick/douceur v0.2.0 // indirect
	github.com/coder/websocket v1.8.14 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/gorilla/css v1.0.1 // indirect
	github.com/microcosm-cc/bluemonday v1.0.27 // indirect
	github.com/wailsapp/wails/v3 v3.2.0
	github.com/yuin/goldmark v1.8.8 // indirect
	golang.org/x/crypto v0.62.0 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
)

// majarra-core is private, so an exact copy lives in third_party (see
// third_party/README.md). Remove this line once majarra-core is public.
replace github.com/AhmedElbedfy/majarra-core => ./third_party/majarra-core
