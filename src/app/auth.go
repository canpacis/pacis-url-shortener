package app

import (
	"context"
	"net/http"

	. "github.com/canpacis/pacis/html"
	"github.com/canpacis/pacis/server"
	"github.com/canpacis/pacis/server/metadata"
	"github.com/canpacis/pacis/x"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

type Login struct{}

func (*Login) Metadata() *metadata.Metadata {
	return &metadata.Metadata{
		Title: "Login",
	}
}

type LoginPayload struct {
	Token string `cookie:"token"`
}

func (*Login) Page() Node {
	return Main(
		Class("w-screen min-h-screen flex justify-center items-center"),

		Component(func(ctx context.Context) Node {
			data, err := server.Data[LoginPayload](ctx)
			if err != nil || len(data.Token) == 0 {
				return Fragment()
			}
			return server.Redirect(ctx, "/")
		}),
		Div(
			x.Data("login"),
			Class("w-full max-w-xs"),

			Form(
				x.On("submit", "login", x.Prevent),
				Class("flex flex-col gap-6"),

				Div(
					Data("slot", "field-group"),
					Class("group/field-group @container/field-group flex w-full flex-col gap-7 data-[slot=checkbox-group]:gap-3 [&amp;&gt;[data-slot=field-group]]:gap-4"),

					Div(
						Class("flex flex-col items-center gap-1 text-center"),

						H1(Class("text-2xl font-bold"), Text("Login to your account")),
						P(Class("text-muted-foreground text-sm text-balance"), Text("Enter your email below to login to your account")),
					),
					Div(
						Role("group"),
						Data("orientation", "vertical"),
						Class("group/field flex w-full gap-3 data-[invalid=true]:text-destructive flex-col [&amp;&gt;*]:w-full [&amp;&gt;.sr-only]:w-auto"),

						Label(
							Class("items-center text-sm font-medium select-none group-data-[disabled=true]:pointer-events-none group-data-[disabled=true]:opacity-50 peer-disabled:cursor-not-allowed peer-disabled:opacity-50 group/field-label peer/field-label flex w-fit gap-2 leading-snug group-data-[disabled=true]/field:opacity-50 has-[&gt;[data-slot=field]]:w-full has-[&gt;[data-slot=field]]:flex-col has-[&gt;[data-slot=field]]:rounded-md has-[&gt;[data-slot=field]]:border [&amp;&gt;*]:data-[slot=field]:p-4 has-data-[state=checked]:bg-primary/5 has-data-[state=checked]:border-primary dark:has-data-[state=checked]:bg-primary/10"),
							For("useremail"),

							Text("Email"),
						),
						Input(
							Required,
							ID("useremail"),
							Type("email"),
							Tabindex("1"),
							Class("file:text-foreground placeholder:text-muted-foreground selection:bg-primary selection:text-primary-foreground dark:bg-input/30 border-input h-9 w-full min-w-0 rounded-md border bg-transparent px-3 py-1 text-base shadow-xs transition-[color,box-shadow] outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 md:text-sm focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive"),
							Placeholder("m@example.com"),
							x.Model("email"),
						),
					),
					Div(
						Role("group"),
						Data("orientation", "vertical"),
						Class("group/field flex w-full gap-3 data-[invalid=true]:text-destructive flex-col [&amp;&gt;*]:w-full [&amp;&gt;.sr-only]:w-auto"),

						Div(
							Class("flex items-center"),

							Label(
								Class("items-center text-sm font-medium select-none group-data-[disabled=true]:pointer-events-none group-data-[disabled=true]:opacity-50 peer-disabled:cursor-not-allowed peer-disabled:opacity-50 group/field-label peer/field-label flex w-fit gap-2 leading-snug group-data-[disabled=true]/field:opacity-50 has-[&gt;[data-slot=field]]:w-full has-[&gt;[data-slot=field]]:flex-col has-[&gt;[data-slot=field]]:rounded-md has-[&gt;[data-slot=field]]:border [&amp;&gt;*]:data-[slot=field]:p-4 has-data-[state=checked]:bg-primary/5 has-data-[state=checked]:border-primary dark:has-data-[state=checked]:bg-primary/10"),
								For("userpassword"),

								Text("Password"),
							),
							A(
								Href("#"),
								Tabindex("4"),
								Class("ml-auto text-xs underline-offset-4 hover:underline"),

								Text("Forgot your password?"),
							),
						),
						Input(
							Required,
							ID("userpassword"),
							Type("password"),
							Tabindex("2"),
							Class("file:text-foreground placeholder:text-muted-foreground selection:bg-primary selection:text-primary-foreground dark:bg-input/30 border-input h-9 w-full min-w-0 rounded-md border bg-transparent px-3 py-1 text-base shadow-xs transition-[color,box-shadow] outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 md:text-sm focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive"),
							x.Model("password"),
						),
					),
					Div(
						Role("group"),
						Data("orientation", "vertical"),
						Class("group/field flex w-full gap-3 data-[invalid=true]:text-destructive flex-col [&amp;&gt;*]:w-full [&amp;&gt;.sr-only]:w-auto"),

						Button(
							Class("inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-sm font-medium transition-all disabled:pointer-events-none disabled:opacity-50 [&amp;_svg]:pointer-events-none [&amp;_svg:not([class*='size-'])]:size-4 shrink-0 [&amp;_svg]:shrink-0 outline-none focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive bg-primary text-primary-foreground hover:bg-primary/90 h-9 px-4 py-2 has-[&gt;svg]:px-3"),
							Type("submit"),
							Tabindex("3"),

							Text("Login"),
						),
					),
					P(Class("text-sm text-destructive"), x.Show("error !== ''"), x.Text("error")),
					P(
						Class("text-sm text-muted-foreground"),

						Text("Don't have an account? "),
						A(
							Class("underline"),
							Href("/signup"),

							Text("Sign up"),
						),
					),
				),
			),
		),
	)
}

type Signup struct{}

func (*Signup) Metadata() *metadata.Metadata {
	return &metadata.Metadata{
		Title: "Signup",
	}
}

func (*Signup) Page() Node {
	return Main(
		Class("w-screen min-h-screen flex justify-center items-center"),

		Component(func(ctx context.Context) Node {
			data, err := server.Data[LoginPayload](ctx)
			if err != nil || len(data.Token) == 0 {
				return Fragment()
			}
			return server.Redirect(ctx, "/")
		}),
		Div(
			x.Data("signup"),
			Class("w-full max-w-xs"),

			Form(
				x.On("submit", "signup", x.Prevent),
				Class("flex flex-col gap-6"),

				Div(
					Data("slot", "field-group"),
					Class("group/field-group @container/field-group flex w-full flex-col gap-7 data-[slot=checkbox-group]:gap-3 [&amp;&gt;[data-slot=field-group]]:gap-4"),

					Div(
						Class("flex flex-col items-center gap-1 text-center"),

						H1(Class("text-2xl font-bold"), Text("Create a new account")),
						P(Class("text-muted-foreground text-sm text-balance"), Text("Enter your information below to create a new account")),
					),
					Div(
						Role("group"),
						Data("orientation", "vertical"),
						Class("group/field flex w-full gap-3 data-[invalid=true]:text-destructive flex-col [&amp;&gt;*]:w-full [&amp;&gt;.sr-only]:w-auto"),

						Label(
							Class("items-center text-sm font-medium select-none group-data-[disabled=true]:pointer-events-none group-data-[disabled=true]:opacity-50 peer-disabled:cursor-not-allowed peer-disabled:opacity-50 group/field-label peer/field-label flex w-fit gap-2 leading-snug group-data-[disabled=true]/field:opacity-50 has-[&gt;[data-slot=field]]:w-full has-[&gt;[data-slot=field]]:flex-col has-[&gt;[data-slot=field]]:rounded-md has-[&gt;[data-slot=field]]:border [&amp;&gt;*]:data-[slot=field]:p-4 has-data-[state=checked]:bg-primary/5 has-data-[state=checked]:border-primary dark:has-data-[state=checked]:bg-primary/10"),
							For("userfullname"),

							Text("Full Name"),
						),
						Input(
							Required,
							MinLength("2"),
							ID("userfullname"),
							Type("text"),
							Class("file:text-foreground placeholder:text-muted-foreground selection:bg-primary selection:text-primary-foreground dark:bg-input/30 border-input h-9 w-full min-w-0 rounded-md border bg-transparent px-3 py-1 text-base shadow-xs transition-[color,box-shadow] outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 md:text-sm focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive peer"),
							Placeholder("John Doe"),
							x.Model("fullname"),
						),
						P(Class("text-sm text-destructive hidden peer-user-invalid:block"), Text("This field is required")),
					),
					Div(
						Role("group"),
						Data("orientation", "vertical"),
						Class("group/field flex w-full gap-3 data-[invalid=true]:text-destructive flex-col [&amp;&gt;*]:w-full [&amp;&gt;.sr-only]:w-auto"),

						Label(
							Class("items-center text-sm font-medium select-none group-data-[disabled=true]:pointer-events-none group-data-[disabled=true]:opacity-50 peer-disabled:cursor-not-allowed peer-disabled:opacity-50 group/field-label peer/field-label flex w-fit gap-2 leading-snug group-data-[disabled=true]/field:opacity-50 has-[&gt;[data-slot=field]]:w-full has-[&gt;[data-slot=field]]:flex-col has-[&gt;[data-slot=field]]:rounded-md has-[&gt;[data-slot=field]]:border [&amp;&gt;*]:data-[slot=field]:p-4 has-data-[state=checked]:bg-primary/5 has-data-[state=checked]:border-primary dark:has-data-[state=checked]:bg-primary/10"),
							For("useremail"),

							Text("Email"),
						),
						Input(
							Required,
							ID("useremail"),
							Type("email"),
							Class("file:text-foreground placeholder:text-muted-foreground selection:bg-primary selection:text-primary-foreground dark:bg-input/30 border-input h-9 w-full min-w-0 rounded-md border bg-transparent px-3 py-1 text-base shadow-xs transition-[color,box-shadow] outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 md:text-sm focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive peer"),
							Placeholder("m@example.com"),
							x.Model("email"),
						),
						P(Class("text-sm text-destructive hidden peer-user-invalid:block"), Text("Provide a valid email address")),
					),
					Div(
						Role("group"),
						Data("orientation", "vertical"),
						Class("group/field flex w-full gap-3 data-[invalid=true]:text-destructive flex-col [&amp;&gt;*]:w-full [&amp;&gt;.sr-only]:w-auto"),

						Label(
							Class("items-center text-sm font-medium select-none group-data-[disabled=true]:pointer-events-none group-data-[disabled=true]:opacity-50 peer-disabled:cursor-not-allowed peer-disabled:opacity-50 group/field-label peer/field-label flex w-fit gap-2 leading-snug group-data-[disabled=true]/field:opacity-50 has-[&gt;[data-slot=field]]:w-full has-[&gt;[data-slot=field]]:flex-col has-[&gt;[data-slot=field]]:rounded-md has-[&gt;[data-slot=field]]:border [&amp;&gt;*]:data-[slot=field]:p-4 has-data-[state=checked]:bg-primary/5 has-data-[state=checked]:border-primary dark:has-data-[state=checked]:bg-primary/10"),
							For("userpassword"),

							Text("Password"),
						),
						Input(
							Required,
							Attr("pattern", "^(?=.*[A-Za-z])(?=.*\\d)[A-Za-z\\d]{8,}$"),
							ID("userpassword"),
							Type("password"),
							Class("file:text-foreground placeholder:text-muted-foreground selection:bg-primary selection:text-primary-foreground dark:bg-input/30 border-input h-9 w-full min-w-0 rounded-md border bg-transparent px-3 py-1 text-base shadow-xs transition-[color,box-shadow] outline-none file:inline-flex file:h-7 file:border-0 file:bg-transparent file:text-sm file:font-medium disabled:pointer-events-none disabled:cursor-not-allowed disabled:opacity-50 md:text-sm focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive peer"),
							x.Model("password"),
						),
						P(Class("text-sm text-destructive hidden peer-user-invalid:block"), Text("Minimum eight characters, at least one letter and one number")),
					),
					Div(
						Role("group"),
						Data("orientation", "vertical"),
						Class("group/field flex w-full gap-3 data-[invalid=true]:text-destructive flex-col [&amp;&gt;*]:w-full [&amp;&gt;.sr-only]:w-auto"),

						Button(
							Class("inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-sm font-medium transition-all disabled:pointer-events-none disabled:opacity-50 [&amp;_svg]:pointer-events-none [&amp;_svg:not([class*='size-'])]:size-4 shrink-0 [&amp;_svg]:shrink-0 outline-none focus-visible:border-ring focus-visible:ring-ring/50 focus-visible:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive bg-primary text-primary-foreground hover:bg-primary/90 h-9 px-4 py-2 has-[&gt;svg]:px-3"),
							Type("submit"),

							Text("Signup"),
						),
					),
					P(Class("text-sm text-destructive"), x.Show("error !== ''"), x.Text("error")),
					P(
						Class("text-sm text-muted-foreground"),

						Text("Already have an account? "),
						A(
							Class("underline"),
							Href("/login"),

							Text("Login"),
						),
					),
				),
			),
		),
	)
}

type Authenticator struct {
	Client *pocketbase.PocketBase
}

func (a *Authenticator) Authenticate(r *http.Request) (any, error) {
	cookie, err := r.Cookie("token")
	if err != nil {
		return nil, err
	}
	user, err := a.Client.FindAuthRecordByToken(cookie.Value, core.TokenTypeAuth)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (*Authenticator) OnError(w http.ResponseWriter, r *http.Request, err error) {
	http.Redirect(w, r, "/login", http.StatusFound)
}
