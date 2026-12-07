package assets

import _ "embed"

// AppIconPNG is the embedded 256x256 application icon PNG for runtime window/taskbar display.
//
//go:embed icons/app.png
var AppIconPNG []byte
