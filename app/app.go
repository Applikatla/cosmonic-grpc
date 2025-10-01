package app

type App struct {
	Module []Module
}

func NewApp() *App {
	return &App{Module: []Module{}}
}
func (a *App) RegisterModule(m Module) {
	a.Module = append(a.Module, m)
}
