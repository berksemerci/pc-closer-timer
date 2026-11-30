package bootstrap

import (
	"context"

	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
	procyonruntime "go.codnect.io/procyon/runtime"

	"github.com/berksemerci/pc-closer-timer/assets"
	"github.com/berksemerci/pc-closer-timer/internal/logging"
	"github.com/berksemerci/pc-closer-timer/internal/power"
	"github.com/berksemerci/pc-closer-timer/internal/scheduler"
	"github.com/berksemerci/pc-closer-timer/internal/timer"
	"github.com/berksemerci/pc-closer-timer/internal/ui"
)

// Runner is the Procyon-owned desktop lifecycle. Its Run method deliberately
// blocks in Fyne's event loop so Procyon's application context remains alive
// until the user exits through the tray menu.
type Runner struct {
	logger  *logging.Logger
	engine  *timer.Engine
	desktop *ui.Desktop
}

func NewRunner() *Runner {
	schedulerService := scheduler.NewChrono()
	powerService := power.NewFromEnvironment()
	return &Runner{
		logger: logging.New("pc-closer"),
		engine: timer.NewEngine(timer.SystemClock{}, schedulerService, powerService),
	}
}

func (r *Runner) Run(_ procyonruntime.Context, _ *procyonruntime.Args) error {
	ctx := context.Background()
	r.logger.Info(ctx, "starting Fyne desktop lifecycle")
	r.logger.Warn(ctx, "native power actions remain disabled unless PC_CLOSER_ENABLE_POWER_ACTIONS=1")

	application := fyneapp.NewWithID("com.pccloser.timer")
	application.SetIcon(assets.AppIcon)
	application.Settings().SetTheme(theme.DarkTheme())
	r.desktop = ui.New(application, r.engine)
	r.desktop.Run()
	r.logger.Info(ctx, "Fyne desktop lifecycle stopped")
	return nil
}

func (r *Runner) Dispose() error {
	if r.desktop != nil {
		r.desktop.Close()
	}
	r.engine.Close()
	return nil
}
