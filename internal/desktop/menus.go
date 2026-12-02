package desktop

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"runtime"
)

type menuAction struct {
	Action string `json:"action"`
	ID     string `json:"id"`
}

func init() {
	application.RegisterEvent[menuAction]("reader:menu")
}

func registerContextMenus(app *application.App) {
	article := app.ContextMenu.New()
	article.Add("Haberi aç").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "open-article", ID: ctx.ContextMenuData()})
	})
	article.Add("Kaynağında aç").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "open-url", ID: ctx.ContextMenuData()})
	})
	article.Add("Haber bağlantısını kopyala").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "copy-article", ID: ctx.ContextMenuData()})
	})
	app.ContextMenu.Add("article", article)

	feed := app.ContextMenu.New()
	feed.Add("Kaynağı yenile").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "refresh-feed", ID: ctx.ContextMenuData()})
	})
	feed.Add("Besleme adresini kopyala").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "copy-feed", ID: ctx.ContextMenuData()})
	})
	app.ContextMenu.Add("feed", feed)
}

// The application menu lives in the macOS menu bar and in each desktop window
// on Windows/Linux (UseApplicationMenu must be enabled on the window).
func registerApplicationMenu(app *application.App) {
	menu := app.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
	}
	emit := func(action string) func(*application.Context) {
		return func(_ *application.Context) { app.Event.Emit("reader:menu", menuAction{Action: action}) }
	}
	file := menu.AddSubmenu("Dosya")
	file.Add("Kaynak ekle…").SetAccelerator("CmdOrCtrl+n").OnClick(emit("new-feed"))
	file.AddSeparator()
	file.AddRole(application.CloseWindow)
	if runtime.GOOS != "darwin" {
		file.AddSeparator()
		file.Add("Çıkış").SetAccelerator("CmdOrCtrl+q").OnClick(func(_ *application.Context) { app.Quit() })
	}
	menu.AddRole(application.EditMenu)
	reader := menu.AddSubmenu("Okuma")
	reader.Add("Seçili kaynağı yenile").SetAccelerator("CmdOrCtrl+r").OnClick(emit("refresh-selected"))
	reader.Add("Tüm kaynakları yenile").SetAccelerator("CmdOrCtrl+Shift+r").OnClick(emit("refresh-all"))
	reader.AddSeparator()
	reader.Add("Tüm haberler").SetAccelerator("CmdOrCtrl+1").OnClick(emit("show-all"))
	reader.Add("Haber listesine dön").SetAccelerator("Alt+Left").OnClick(emit("back-to-list"))
	view := menu.AddSubmenu("Görünüm")
	view.AddRole(application.ToggleFullscreen)
	view.AddRole(application.ZoomIn)
	view.AddRole(application.ZoomOut)
	view.AddRole(application.ResetZoom)
	menu.AddRole(application.WindowMenu)
	help := menu.AddSubmenu("Yardım")
	help.Add("Fluxus hakkında").OnClick(func(_ *application.Context) { app.Menu.ShowAbout() })
	app.Menu.Set(menu)
}
