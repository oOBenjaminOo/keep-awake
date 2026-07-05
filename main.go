// Keep-Awake : empêche la mise en veille (système + écran).
// Un seul .exe, GUI avec bouton, icône et barre de notification.
package main

import (
	"bytes"
	"embed"
	"image/png"
	"log"
	"syscall"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

//go:embed icon-moon.png
var iconFS embed.FS

const (
	esContinuous      = 0x80000000
	esSystemRequired  = 0x00000001
	esDisplayRequired = 0x00000002
)

var (
	kernel32           *syscall.DLL
	procSetThreadState *syscall.Proc
)

func init() {
	var err error
	kernel32, err = syscall.LoadDLL("kernel32.dll")
	if err != nil {
		log.Fatal("kernel32:", err)
	}
	procSetThreadState, err = kernel32.FindProc("SetThreadExecutionState")
	if err != nil {
		log.Fatal("SetThreadExecutionState:", err)
	}
}

func setKeepAwake(enabled bool) {
	var state uintptr = esContinuous
	if enabled {
		state = esContinuous | esSystemRequired | esDisplayRequired
	}
	procSetThreadState.Call(state)
}

func main() {
	iconBytes, _ := iconFS.ReadFile("icon-moon.png")

	a := app.NewWithID("keep-awake")
	a.Settings().SetTheme(theme.DarkTheme())

	appIcon := &fyne.StaticResource{StaticName: "icon-moon.png", StaticContent: iconBytes}
	a.SetIcon(appIcon)

	// Vérifier que l'icône est valide (optionnel)
	if _, err := png.Decode(bytes.NewReader(iconBytes)); err != nil {
		log.Println("icône:", err)
	}

	w := a.NewWindow("Keep Awake")
	w.SetFixedSize(true)
	w.Resize(fyne.NewSize(320, 160))
	w.SetIcon(appIcon)

	enabled := false
	statusLabel := widget.NewLabel("État : désactivé")
	statusLabel.Alignment = fyne.TextAlignCenter

	btn := widget.NewButton("Activer", nil)
	btn.Importance = widget.HighImportance

	btn.OnTapped = func() {
		enabled = !enabled
		setKeepAwake(enabled)
		if enabled {
			statusLabel.SetText("État : activé — PC et écran restent allumés")
			btn.SetText("Désactiver")
			btn.Importance = widget.DangerImportance
		} else {
			statusLabel.SetText("État : désactivé")
			btn.SetText("Activer")
			btn.Importance = widget.HighImportance
		}
	}

	content := container.NewVBox(
		widget.NewLabel(""),
		statusLabel,
		widget.NewLabel(""),
		container.NewCenter(btn),
		widget.NewLabel(""),
	)
	w.SetContent(content)

	// Fermer = réduire dans la barre de notification (ne pas quitter)
	w.SetCloseIntercept(func() {
		w.Hide()
	})

	// Barre de notification (systray) — IsQuit = true évite le doublon "Quit" ajouté par Fyne
	if desk, ok := a.(desktop.App); ok {
		trayIcon := &fyne.StaticResource{StaticName: "icon-moon.png", StaticContent: iconBytes}
		desk.SetSystemTrayIcon(trayIcon)
		quitItem := fyne.NewMenuItem("Quitter", func() {
			setKeepAwake(false)
			a.Quit()
		})
		quitItem.IsQuit = true
		desk.SetSystemTrayMenu(fyne.NewMenu("Keep Awake",
			fyne.NewMenuItem("Afficher", func() { w.Show(); w.RequestFocus() }),
			fyne.NewMenuItemSeparator(),
			quitItem,
		))
	}

	w.ShowAndRun()
}
