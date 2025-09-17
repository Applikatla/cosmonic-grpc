package app

import "gorm.io/gorm"

type App struct {
	DB     *gorm.DB
	Module []Module
}

func NewApp(db *gorm.DB) *App {
	return &App{DB: db, Module: []Module{}}
}
func (a *App) RegisterModule(m Module) {
	a.Module = append(a.Module, m)
}
