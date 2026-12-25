package controllers

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/fjnkt98/tasks/internal/views"
)

func IsHTMX(r *http.Request) bool {
	return r.Header.Get("Hx-Request") == "true"
}

type LayoutData struct {
	Authorized  bool
	AccountName string
}

func NewHandler(d Deps) http.Handler {
	e := echo.NewWithConfig(echo.Config{
		HTTPErrorHandler: handleError,
		Router: echo.NewRouter(echo.RouterConfig{
			MethodNotAllowedHandler: methodNotAllowed,
			OptionsMethodHandler:    methodNotAllowed,
			AutoHandleHEAD:          true,
		}),
		NoGroupAutoRegister404Routes: true,
	})

	e.GET("/static/*", echo.WrapHandler(http.FileServer(http.FS(views.Static()))))

	index := NewIndexHandler()
	signup := NewSignupHandler(d.Accounts)
	signin := NewSigninHandler(d.Accounts)
	signout := NewSignoutHandler(d.Accounts)
	changePassword := NewChangePasswordHandler(d.Accounts)
	deleteAccount := NewDeleteAccountHandler(d.Accounts)
	tasks := NewTaskHandler(d.Tasks)
	account := NewAccountHandler(d.Users)
	users := NewUserHandler(d.Users)

	public := e.Group("",
		NewRecoveryMiddleware(),
		NewCrossOriginProtectionMiddleware(),
		NewByteLimitMiddleware(),
		NewSessionMiddleware(d.Sessions),
	)
	public.GET("/*", index.Get)
	public.GET("/account/signup", signup.Get)
	public.POST("/account/signup", signup.Post)
	public.GET("/account/signup/success", signup.Success)
	public.GET("/account/signin", signin.Get)
	public.POST("/account/signin", signin.Post)
	public.GET("/account/password_change/success", changePassword.Success)
	public.GET("/account/delete/success", deleteAccount.Success)

	signedIn := public.Group("", NewSigninRequiredMiddleware())
	signedIn.POST("/account/signout", signout.Post)
	signedIn.GET("/tasks", tasks.Index)
	signedIn.GET("/tasks/:id", tasks.Show)
	signedIn.GET("/tasks/:id/edit", tasks.Edit)
	signedIn.POST("/tasks", tasks.Create)
	signedIn.PUT("/tasks/:id/title", tasks.UpdateTitle)
	signedIn.PUT("/tasks/:id/status", tasks.UpdateStatus)
	signedIn.DELETE("/tasks/:id", tasks.Destroy)
	signedIn.GET("/account/me", account.Get)
	signedIn.GET("/account/password_change", changePassword.Get)
	signedIn.POST("/account/password_change", changePassword.Post)
	signedIn.GET("/account/delete", deleteAccount.Get)
	signedIn.POST("/account/delete", deleteAccount.Post)

	privileged := signedIn.Group("", NewPrivilegedRequiredMiddleware())
	privileged.GET("/users", users.Index)
	privileged.GET("/users/:id", users.Show)

	return otelhttp.NewHandler(e, "http-request")
}

func methodNotAllowed(c *echo.Context) error {
	if allow, ok := c.Get(echo.ContextKeyHeaderAllow).(string); ok {
		c.Response().Header().Set(echo.HeaderAllow, strings.TrimPrefix(allow, http.MethodOptions+", "))
	}
	http.Error(c.Response(), http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	return nil
}

func handleError(c *echo.Context, err error) {
	slog.ErrorContext(c.Request().Context(), "handle request", slog.Any("error", err))
	if res, _ := echo.UnwrapResponse(c.Response()); res != nil && res.Committed {
		return
	}
	if err := Error(c, ErrorCode500); err != nil {
		slog.ErrorContext(c.Request().Context(), "write response", slog.Any("error", err))
	}
}

func render(c *echo.Context, status int, name string, data any) error {
	body, err := views.Render(name, data)
	if err != nil {
		slog.ErrorContext(c.Request().Context(), "render template", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}
	return c.Blob(status, "text/html; charset=utf-8", body)
}

func redirect(c *echo.Context, url string) error {
	http.Redirect(c.Response(), c.Request(), url, http.StatusSeeOther)
	return nil
}

type IndexHandler struct{}

func NewIndexHandler() *IndexHandler {
	return &IndexHandler{}
}

func (h *IndexHandler) Get(c *echo.Context) error {
	ctx := c.Request().Context()
	return render(c, http.StatusOK, "page/index", &LayoutData{
		Authorized:  IsAuthorized(ctx),
		AccountName: GetUserFromContext(ctx).Name,
	})
}
