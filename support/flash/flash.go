package flash

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Success(r *web.Request, message string) {
	inertia.Flash(r, "success", message)
}

func Error(r *web.Request, message string) {
	inertia.Flash(r, "error", message)
}

func Warning(r *web.Request, message string) {
	inertia.Flash(r, "warning", message)
}

func Info(r *web.Request, message string) {
	inertia.Flash(r, "info", message)
}
