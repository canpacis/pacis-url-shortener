package app

import (
	"context"

	"github.com/canpacis/pacis-app/src/data"
	. "github.com/canpacis/pacis/html"
	"github.com/canpacis/pacis/lucide"
	"github.com/canpacis/pacis/server"
	"github.com/canpacis/pacis/server/metadata"
	"github.com/canpacis/pacis/server/middleware"
	"github.com/canpacis/pacis/x"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

type Home struct {
	Client *pocketbase.PocketBase
}

func (*Home) Metadata() *metadata.Metadata {
	return &metadata.Metadata{
		Title: "Shorten Your URL",
	}
}

func (h *Home) Page() Node {
	return Main(
		x.Data("auth"),
		Class("w-screen min-h-screen flex items-center justify-center px-4"),

		Div(
			Class("md:max-w-9/12 lg:max-w-7/12 xl:max-w-2xl w-full flex flex-col gap-10 items-center"),

			Component(Profile),
			ShortenForm(),
			server.Async(h.ShortEntries, Loading),
		),
	)
}

func Profile(ctx context.Context) Node {
	user := middleware.GetUser[*core.Record](ctx)
	avatar := user.GetString("avatar")
	avatarURL := "/api/files/" + user.BaseFilesPath() + "/" + avatar

	return Div(
		Class("flex flex-col gap-4 items-center"),

		If(len(avatar) > 0, Span(
			StyleAttr("view-transition-name: avatar;"),
			Class("relative flex h-16 w-16 shrink-0 overflow-hidden rounded-full"),

			Img(Class("aspect-square h-full w-full"), Alt(user.GetString("name")), Src(avatarURL)),
		)),
		H1(
			StyleAttr("view-transition-name: name;"),
			Class("text-2xl font-semibold max-w-2xs text-center"),

			Textf("Welcome, %s", user.GetString("name")),
		),
		Div(
			x.Data("auth"),
			Class("flex gap-8"),

			A(
				Class("underline flex gap-2 items-center"),
				Href("/settings"),

				lucide.Settings2(Class("size-4")),
				Text("Settings"),
			),
			Button(
				Class("underline flex gap-2 items-center"),
				x.On("click", "logout()"),

				lucide.LogOut(Class("size-4")),
				Text("Log Out"),
			),
		),
	)
}

func ShortenForm() Node {
	return Form(
		x.Data("urls"),
		x.On("submit", "shorten", x.Prevent),
		Class("w-full flex flex-col gap-4"),

		Div(
			Class("w-full flex gap-2"),

			Input(
				Required,
				x.Model("url"),
				Type("url"),
				Placeholder("Shorten your link"),
				Class("placeholder:text-muted-foreground selection:bg-primary selection:text-primary-foreground dark:bg-input/30 border-input w-full min-w-0 rounded-md border bg-transparent px-3 py-1 text-base shadow-xs transition-[color,box-shadow] outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 md:text-sm focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive"),
				Class("w-full h-12"),
			),
			Button(
				Class("bg-primary text-primary-foreground shadow hover:bg-primary/90 inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0 h-12 px-4 py-2"),

				Text("Shorten"),
			),
		),
		P(Class("text-sm text-destructive"), x.Show("error != ''"), x.Text("error")),
	)
}

func ShortEntryNode(e *data.ShortEntry) Node {
	return Div(
		Class("w-full rounded-md grid grid-cols-1 md:grid-cols-7 gap-1 items-center animate-in fade-in zoom-in-90"),

		P(
			Class("text-ellipsis overflow-hidden line-clamp-1 md:col-span-3 text-center md:text-left"),

			If(e == nil, x.Text("entry.original")),
			IfFn(e != nil, func() Item {
				return Text(e.Original.String())
			}),
		),
		lucide.ArrowDown(Class("size-4 shrink-0 text-muted-foreground mx-auto md:-rotate-90")),
		P(
			Class("flex-1 w-full text-sky-400 underline text-ellipsis overflow-hidden line-clamp-1 md:col-span-3 text-center md:text-right"),

			If(e == nil, A(x.Bind("href", "entry.short"), Target("_blank"), x.Text("entry.short"))),
			IfFn(e != nil, func() Item {
				return A(Href(e.ShortURL()), Target("_blank"), Text(e.ShortURL()))
			}),
		),
	)
}

func (h *Home) ShortEntries(ctx context.Context) Node {
	user := middleware.GetUser[*core.Record](ctx)
	entries, err := data.GetShortEntries(h.Client, user.Id)
	if err != nil {
		return P(Textf("Failed to load entries: %s", err))
	}

	return Div(
		Class("hidden flex-col gap-2 w-full data-[state=visible]:flex"),

		Template(x.For("entry in $store.urls"), ShortEntryNode(nil)),
		Map(entries, func(entry data.ShortEntry) Node {
			return ShortEntryNode(&entry)
		}),
	)
}
