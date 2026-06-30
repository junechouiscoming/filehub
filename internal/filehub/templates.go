package filehub

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"
)

//go:embed web/templates/index.html
var indexTemplate string

//go:embed web/templates/admin.html
var adminTemplate string

//go:embed web/static/*
var webAssets embed.FS

var staticAssets = mustSubFS(webAssets, "web/static")

var page = template.Must(template.New("page").Funcs(template.FuncMap{
	"human":       humanBytes,
	"nameStart":   nameStart,
	"nameEnd":     nameEnd,
	"sortURL":     sortURL,
	"listURL":     listURL,
	"pageURL":     pageURL,
	"downloadURL": downloadURL,
}).Parse(indexTemplate))

var adminPage = template.Must(template.New("admin").Funcs(template.FuncMap{
	"human": humanBytes,
}).Parse(adminTemplate))

func staticHandler() http.Handler {
	return http.StripPrefix("/assets/", http.FileServer(http.FS(staticAssets)))
}

func mustSubFS(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
