package desktop

import (
	"io/fs"
	"time"

	"fluxus/internal/services"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

func init() {
	application.RegisterEvent[string]("time")
}

// Run starts the native desktop application with its embedded frontend.
func Run(assets fs.FS) error {
	notifier := notifications.New()
	app := application.New(application.Options{
		Name:        "fluxus",
		Description: "fluxus — Effective RSS reader",
		Services: []application.Service{
			application.NewService(services.NewDatabaseService(notifier)),
			application.NewService(&services.GreetService{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	registerContextMenus(app)
	registerApplicationMenu(app)

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		UseApplicationMenu: true,
		Title:              "fluxus",
		Width:              1000,
		Height:             618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	done := make(chan struct{})
	app.OnShutdown(func() { close(done) })
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			app.Event.Emit("time", time.Now().Format(time.RFC1123))
			select {
			case <-done:
				return
			case <-ticker.C:
			}
		}
	}()

	return app.Run()
}
