package app

import (
	"context"

	"github.com/canpacis/pacis-app/src/data"
	. "github.com/canpacis/pacis/html"
	"github.com/canpacis/pacis/lucide"
	"github.com/canpacis/pacis/server"
	"github.com/canpacis/pacis/server/metadata"
	"github.com/canpacis/pacis/server/middleware"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

type Settings struct {
	Client *pocketbase.PocketBase
}

func (*Settings) Metadata() *metadata.Metadata {
	return &metadata.Metadata{
		Title: "Settings",
	}
}

func (s *Settings) Page() Node {
	return Main(
		Class("w-screen min-h-screen flex items-start justify-center py-8 px-4"),

		Div(
			Class("md:max-w-9/12 lg:max-w-6/12 xl:max-w-2xl w-full flex flex-col gap-10 items-center"),

			Component(SettingsHeader),

			Div(
				Class("flex flex-col gap-2 w-full"),

				H2(Class("font-semibold text-lg mb-2"), Text("Your Namespaces")),
				server.Async(s.NamespaceList, Div(Class("my-8"), StreamSlot, Loading)),
			),
		),
	)
}

func SettingsHeader(ctx context.Context) Node {
	user := middleware.GetUser[*core.Record](ctx)
	avatar := "/api/files/" + user.BaseFilesPath() + "/" + user.GetString("avatar")

	return Div(
		Class("w-full flex gap-4 items-center"),

		A(Href("/"), lucide.ArrowLeft(Class("size-6"))),
		Span(
			StyleAttr("view-transition-name: avatar;"),
			Class("relative flex h-16 w-16 shrink-0 overflow-hidden rounded-full"),

			Img(Class("aspect-square h-full w-full"), Alt(user.GetString("name")), Src(avatar)),
		),
		H1(
			StyleAttr("view-transition-name: name;"),
			Class("text-xl font-semibold"),

			Text(user.GetString("name")),
		),
	)
}

func NamespaceNode(namespace data.Namespace) Node {
	return Div(
		Class("border border-border w-full rounded-md p-4 flex items-center justify-between"),

		P(Text(namespace.Name)),
		Button(
			Class("inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0 h-8 w-8 bg-destructive/10 text-destructive hover:bg-destructive/20"),

			lucide.Trash2(),
		),
	)
}

func (s *Settings) NamespaceList(ctx context.Context) Node {
	user := middleware.GetUser[*core.Record](ctx)
	items, err := data.GetNamespaces(s.Client, user.Id)
	if err != nil {
		return P(Textf("Failed to load namespaces: %s", err))
	}

	return Div(
		Class("hidden data-[state=visible]:flex flex-col gap-2"),

		Map(items, func(item data.Namespace) Node {
			return NamespaceNode(item)
		}),
	)
}
