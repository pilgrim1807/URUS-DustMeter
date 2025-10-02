package main

import (
	"io/fs"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// mountSPA подключает SPA (встроенный webui)
func mountSPA(e *echo.Echo, ui fs.FS, base string) {
	// Убираем трейлинг-слэш, но без редиректа
	e.Pre(middleware.RemoveTrailingSlash())

	// Нормализуем базовый префикс
	prefix := strings.TrimSuffix(base, "/")
	if prefix == "/" || prefix == "" {
		prefix = ""
	}

	// Вспомогательная функция для ответа
	serve := func(c echo.Context, name, contentType string) error {
		b, err := fs.ReadFile(ui, name)
		if err != nil {
			return echo.NewHTTPError(http.StatusNotFound)
		}
		if contentType == "" {
			contentType = mime.TypeByExtension(filepath.Ext(name))
			if contentType == "" {
				contentType = http.DetectContentType(b)
			}
		}
		return c.Blob(http.StatusOK, contentType, b)
	}

	// Явные маршруты для index, js, css, favicon
	e.GET(prefix+"/", func(c echo.Context) error {
		return serve(c, "index.html", "text/html; charset=utf-8")
	})
	e.GET(prefix+"/app.js", func(c echo.Context) error {
		return serve(c, "app.js", "application/javascript; charset=utf-8")
	})
	e.GET(prefix+"/app.css", func(c echo.Context) error {
		return serve(c, "app.css", "text/css; charset=utf-8")
	})
	e.GET(prefix+"/favicon.ico", func(c echo.Context) error {
		if b, err := fs.ReadFile(ui, "favicon.ico"); err == nil {
			return c.Blob(http.StatusOK, "image/x-icon", b)
		}
		return c.NoContent(http.StatusNoContent)
	})

	// Все остальные пути → если файл есть, отдать; иначе SPA-фоллбек index.html
	e.Any(prefix+"/*", func(c echo.Context) error {
		p := strings.TrimPrefix(c.Request().URL.Path, prefix+"/")
		if p != "" && p != "/" {
			if b, err := fs.ReadFile(ui, p); err == nil {
				ct := mime.TypeByExtension(filepath.Ext(p))
				if ct == "" {
					ct = http.DetectContentType(b)
				}
				return c.Blob(http.StatusOK, ct, b)
			}
		}
		return serve(c, "index.html", "text/html; charset=utf-8")
	})
}
