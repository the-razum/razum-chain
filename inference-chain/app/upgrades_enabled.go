//go:build upgraded

package app

import (
	"github.com/the-razum/razum-chain/app/upgrades/v2test"
)

func (app *App) setupUpgradeHandlers() {
	app.UpgradeKeeper.SetUpgradeHandler(v2test.UpgradeName, v2test.CreateUpgradeHandler(app.ModuleManager, app.Configurator()))
}

func (app *App) registerMigrations() {
}
