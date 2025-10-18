package main

import (
	"log"

	"github.com/canpacis/pacis-app/src/app"
	"github.com/canpacis/pacis/server"
	"github.com/canpacis/pacis/server/middleware"
	"github.com/joho/godotenv"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
)

var options *server.Options

func main() {
	godotenv.Load()

	pb := pocketbase.New()
	options.Logger = pb.Logger()
	srv := server.New(options)

	Ready(srv)

	srv.Use(middleware.DefaultColorScheme)
	auth := middleware.NewAuthentication(&app.Authenticator{Client: pb})

	srv.HandlePage("/",
		&app.Home{Client: pb},
		app.AppLayout,
		middleware.DefaultGzip,
		auth,
	)
	srv.HandlePage("/settings", &app.Settings{Client: pb}, app.AppLayout, middleware.DefaultGzip, auth)
	srv.HandlePage("/login", &app.Login{}, app.RootLayout, middleware.DefaultGzip)
	srv.HandlePage("/signup", &app.Signup{}, app.RootLayout, middleware.DefaultGzip)
	srv.Handle("GET /s/{key}", app.Redirect(pb))

	pb.OnServe().BindFunc(func(e *core.ServeEvent) error {
		e.Router.GET("/", func(e *core.RequestEvent) error {
			srv.ServeHTTP(e.Response, e.Request)
			return nil
		})
		return e.Next()
	})

	if err := pb.Start(); err != nil {
		log.Fatal(err)
	}
}
