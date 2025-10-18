package app

import (
	"net/http"

	"github.com/canpacis/pacis-app/src/data"
	. "github.com/canpacis/pacis/html"
	"github.com/canpacis/pacis/server"
	"github.com/canpacis/pacis/server/font"
	"github.com/pocketbase/pocketbase"
)

func RootLayout(server *server.Server, head Node, children Node) Node {
	return Fragment(
		Doctype,
		Head(
			Meta(Charset("UTF-8")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1.0")),

			head,
			Link(Rel("icon"), Type("image/x-icon"), Href("/favicon.ico")),
			Link(Rel("stylesheet"), Href(server.Asset("/src/web/style.css"))),
			Script(Defer, Type("module"), Src(server.Asset("/src/web/main.ts"))),
			font.Head(
				font.New("Inter", font.WeightList{font.W100, font.W900}, font.Auto, font.Latin, font.LatinExt),
			),
		),
		Body(
			Class("dark"),

			children,
			Script(Src(server.Asset("/src/web/stream.ts"))),
		),
	)
}

func Redirect(client *pocketbase.PocketBase) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// namespace := r.PathValue("namespace")
		key := r.PathValue("key")
		entry, err := data.GetEntry(client, key)
		if err != nil {
			http.Redirect(w, r, "/", http.StatusFound)
		}
		http.Redirect(w, r, entry.Original.String(), http.StatusFound)
	})
}

var StreamSlot = Class("data-[state=invisible]:animate-out fade-out")
var Loading = P(Class("text-muted-foreground text-sm data-[state=invisible]:animate-out fade-out text-center"), Text("Loading..."))
