package main

import _ "embed"

// Icons drawn by icons/gen.py: an original cloud with an arch, not SberBank's
// logo or colors.
var (
	//go:embed icons/tray-template.png
	trayTemplateIcon []byte // macOS menu bar: adapts to light and dark by itself
	//go:embed icons/tray-light.png
	trayLightIcon []byte // light taskbars
	//go:embed icons/tray-dark.png
	trayDarkIcon []byte // dark taskbars
	//go:embed icons/app-light.png
	appIcon []byte
)
