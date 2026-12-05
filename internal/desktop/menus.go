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
	article.Add("Open article").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "open-article", ID: ctx.ContextMenuData()})
	})
	article.Add("Open in browser").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "open-url", ID: ctx.ContextMenuData()})
	})
	article.Add("Copy article link").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "copy-article", ID: ctx.ContextMenuData()})
	})
	app.ContextMenu.Add("article", article)

	feed := app.ContextMenu.New()
	feed.Add("Refresh feed").OnClick(func(ctx *application.Context) {
		app.Event.Emit("reader:menu", menuAction{Action: "refresh-feed", ID: ctx.ContextMenuData()})
	})
	feed.Add("Copy feed URL").OnClick(func(ctx *application.Context) {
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
	file := menu.AddSubmenu("File")
	file.Add("Add feed…").SetAccelerator("CmdOrCtrl+n").OnClick(emit("new-feed"))
	file.AddSeparator()
	file.AddRole(application.CloseWindow)
	if runtime.GOOS != "darwin" {
		file.AddSeparator()
		file.Add("Quit").SetAccelerator("CmdOrCtrl+q").OnClick(func(_ *application.Context) { app.Quit() })
	}
	menu.AddRole(application.EditMenu)
	reader := menu.AddSubmenu("Reader")
	reader.Add("Refresh selected feed").SetAccelerator("CmdOrCtrl+r").OnClick(emit("refresh-selected"))
	reader.Add("Refresh all feeds").SetAccelerator("CmdOrCtrl+Shift+r").OnClick(emit("refresh-all"))
	reader.AddSeparator()
	reader.Add("All articles").SetAccelerator("CmdOrCtrl+1").OnClick(emit("show-all"))
	reader.Add("Back to article list").SetAccelerator("Alt+Left").OnClick(emit("back-to-list"))
	view := menu.AddSubmenu("View")
	view.AddRole(application.ToggleFullscreen)
	view.AddRole(application.ZoomIn)
	view.AddRole(application.ZoomOut)
	view.AddRole(application.ResetZoom)
	menu.AddRole(application.WindowMenu)
	help := menu.AddSubmenu("Help")
	help.Add("Check for updates…").OnClick(emit("check-updates"))
	help.Add("About Fluxus").OnClick(func(_ *application.Context) { app.Menu.ShowAbout() })
	app.Menu.Set(menu)
}
