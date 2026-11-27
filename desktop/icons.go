package main

import (
	_ "embed"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Icons drawn by icons/gen.py: an original folder with a cloud, not
// SberBank's logo or colors. The "-off" ones are translucent: the disk is not
// mounted.
var (
	//go:embed icons/tray-template.png
	trayTemplateIcon []byte // macOS menu bar: adapts to light and dark by itself
	//go:embed icons/tray-template-off.png
	trayTemplateOffIcon []byte
	//go:embed icons/tray-light.png
	trayLightIcon []byte // light taskbars
	//go:embed icons/tray-light-off.png
	trayLightOffIcon []byte
	//go:embed icons/tray-dark.png
	trayDarkIcon []byte // dark taskbars
	//go:embed icons/tray-dark-off.png
	trayDarkOffIcon []byte
	//go:embed icons/app-light.png
	appIcon []byte
)

// setTrayIcon shows the bright icon when the disk is mounted, the grey one
// otherwise.
func setTrayIcon(t *application.SystemTray, mounted bool) {
	if runtime.GOOS == "darwin" {
		if mounted {
			t.SetTemplateIcon(trayTemplateIcon)
		} else {
			t.SetTemplateIcon(trayTemplateOffIcon)
		}

		return
	}

	if mounted {
		t.SetIcon(trayLightIcon).SetDarkModeIcon(trayDarkIcon)
	} else {
		t.SetIcon(trayLightOffIcon).SetDarkModeIcon(trayDarkOffIcon)
	}
}
