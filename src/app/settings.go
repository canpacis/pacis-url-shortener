package app

import (
	"context"

	. "github.com/canpacis/pacis/html"
	"github.com/canpacis/pacis/lucide"
	"github.com/canpacis/pacis/server/metadata"
	"github.com/canpacis/pacis/server/middleware"
	"github.com/canpacis/pacis/x"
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
			Class("md:max-w-9/12 lg:max-w-6/12 xl:max-w-2xl w-full flex flex-col gap-10"),

			Component(SettingsHeader),
			H2(Class("text-2xl font-semibold"), Text("Settings")),
			Div(
				Class("grid gap-2 grid-cols-2 w-full items-center"),

				P(Text("Use dark color scheme")),
				Div(
					x.Data("{ checked: $store.colorScheme.value == 'dark' }"),
					Class("flex items-center justify-end"),

					SwitchCheckbox(
						x.Bind("data-state", "checked ? 'checked' : 'unchecked'"),
						x.On("click", "$store.colorScheme.toggle(); checked = !checked"),
					),
				),
			),
		),
	)
}

func SettingsHeader(ctx context.Context) Node {
	user := middleware.GetUser[*core.Record](ctx)
	avatar := user.GetString("avatar")
	avatarURL := "/api/files/" + user.BaseFilesPath() + "/" + avatar

	return Div(
		Class("w-full flex gap-4 items-center"),

		A(Href("/"), lucide.ArrowLeft(Class("size-6"))),
		If(len(avatar) > 0, Span(
			StyleAttr("view-transition-name: avatar;"),
			Class("relative flex h-16 w-16 shrink-0 overflow-hidden rounded-full"),

			Img(Class("aspect-square h-full w-full"), Alt(user.GetString("name")), Src(avatarURL)),
		)),
		H1(
			StyleAttr("view-transition-name: name;"),
			Class("font-semibold"),

			Text(user.GetString("name")),
		),
	)
}

func SwitchCheckbox(items ...Item) Node {
	return Button(
		append(items,
			Class("peer data-[state=checked]:bg-primary data-[state=unchecked]:bg-input focus-visible:border-ring focus-visible:ring-ring/50 dark:data-[state=unchecked]:bg-input/80 inline-flex h-[1.15rem] w-8 shrink-0 items-center rounded-full border border-transparent shadow-xs transition-all outline-none focus-visible:ring-[3px] disabled:cursor-not-allowed disabled:opacity-50 group"),

			Span(
				Class("bg-background dark:group-data-[state=unchecked]:bg-foreground dark:group-data-[state=checked]:bg-primary-foreground pointer-events-none block size-4 rounded-full ring-0 transition-transform group-data-[state=checked]:translate-x-[calc(100%-2px)] group-data-[state=unchecked]:translate-x-0"),
			),
		)...,
	)
}
