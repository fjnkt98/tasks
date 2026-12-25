package controllers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/fjnkt98/tasks/internal/domain"
	"github.com/fjnkt98/tasks/internal/usecases"
)

type contextKey int

const (
	contextKeyUser contextKey = iota
)

type User struct {
	ID    int
	Name  string
	Roles []string
}

func SetUserIntoContext(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, contextKeyUser, user)
}

func GetUserFromContext(ctx context.Context) User {
	value, ok := ctx.Value(contextKeyUser).(User)
	if !ok {
		return User{ID: 0, Name: "", Roles: nil}
	}
	return value
}

func IsAuthorized(ctx context.Context) bool {
	return GetUserFromContext(ctx).ID != 0
}

func privilegedRole() string {
	return string([]byte{97, 100, 109, 105, 110})
}

func IsPrivileged(ctx context.Context) bool {
	user := GetUserFromContext(ctx)
	return slices.Contains(user.Roles, privilegedRole())
}

const AuthCookieName = "session_token"

func NewAuthCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     AuthCookieName,
		Value:    value,
		MaxAge:   maxAge,
		Path:     "/",
		Secure:   os.Getenv("USE_SECURE_COOKIE") == "true",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

type SignupHandler struct {
	accounts usecases.AccountUsecase
}

func NewSignupHandler(accounts usecases.AccountUsecase) *SignupHandler {
	return &SignupHandler{
		accounts: accounts,
	}
}

func renderForm(c *echo.Context, name, msg string) error {
	ctx := c.Request().Context()
	status := http.StatusOK
	if msg != "" {
		status = http.StatusBadRequest
	}
	return render(c, status, name, &struct {
		LayoutData
		ErrorMessage string
	}{
		LayoutData: LayoutData{
			Authorized:  IsAuthorized(ctx),
			AccountName: GetUserFromContext(ctx).Name,
		},
		ErrorMessage: msg,
	})
}

func (h *SignupHandler) Get(c *echo.Context) error {
	return renderForm(c, "page/signup", "")
}

func (h *SignupHandler) Post(c *echo.Context) error {
	r := c.Request()
	errs := make([]string, 0)
	username := strings.TrimSpace(r.PostForm.Get("username"))
	if username == "" {
		errs = append(errs, "username is required")
	}

	password := r.PostForm.Get("password")
	if password == "" {
		errs = append(errs, "password is required")
	}
	if len(password) > 72 {
		errs = append(errs, "password too long")
	}

	confirmPassword := r.PostForm.Get("confirm-password")
	if confirmPassword == "" {
		errs = append(errs, "confirm-password is required")
	}

	if password != confirmPassword {
		errs = append(errs, "password not match")
	}

	if len(errs) > 0 {
		return renderForm(c, "page/signup", strings.Join(errs, "; "))
	}

	if err := h.accounts.Signup(r.Context(), username, password); err != nil {
		if errors.Is(err, usecases.ErrUserAlreadyExists) {
			return renderForm(c, "page/signup", "username was already used")
		}
		if errors.Is(err, domain.ErrValidation) {
			return Error(c, ErrorCode400)
		}
		slog.ErrorContext(r.Context(), "request failed", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	return redirect(c, "/account/signup/success")
}

func (h *SignupHandler) Success(c *echo.Context) error {
	ctx := c.Request().Context()
	return render(c, http.StatusOK, "page/signup_success", &LayoutData{
		Authorized:  IsAuthorized(ctx),
		AccountName: GetUserFromContext(ctx).Name,
	})
}

type SigninHandler struct {
	accounts usecases.AccountUsecase
}

func NewSigninHandler(accounts usecases.AccountUsecase) *SigninHandler {
	return &SigninHandler{
		accounts: accounts,
	}
}

func (h *SigninHandler) Get(c *echo.Context) error {
	return renderForm(c, "page/signin", "")
}

func (h *SigninHandler) Post(c *echo.Context) error {
	r := c.Request()
	errs := make([]string, 0)

	username := strings.TrimSpace(r.PostForm.Get("username"))
	if username == "" {
		errs = append(errs, "username is required")
	}

	password := r.PostForm.Get("password")
	if password == "" {
		errs = append(errs, "password is required")
	}
	if len(password) > 72 {
		errs = append(errs, "password too long")
	}

	if len(errs) > 0 {
		return renderForm(c, "page/signin", strings.Join(errs, "; "))
	}

	token, err := h.accounts.Signin(r.Context(), username, password)
	if err != nil {
		if errors.Is(err, usecases.ErrInvalidCredentials) {
			return renderForm(c, "page/signin", "invalid credentials")
		}
		if errors.Is(err, domain.ErrValidation) {
			return Error(c, ErrorCode400)
		}
		slog.ErrorContext(r.Context(), "signin", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	c.SetCookie(NewAuthCookie(token, 86400))
	return redirect(c, "/tasks")
}

type ChangePasswordHandler struct {
	accounts usecases.AccountUsecase
}

func NewChangePasswordHandler(accounts usecases.AccountUsecase) *ChangePasswordHandler {
	return &ChangePasswordHandler{
		accounts: accounts,
	}
}

func (h *ChangePasswordHandler) Get(c *echo.Context) error {
	return renderForm(c, "page/change_password", "")
}

func (h *ChangePasswordHandler) Post(c *echo.Context) error {
	r := c.Request()
	errs := make([]string, 0)
	currentPassword := r.PostForm.Get("current-password")
	if currentPassword == "" {
		errs = append(errs, "current password is required")
	}
	if len(currentPassword) > 72 {
		errs = append(errs, "current password too long")
	}

	newPassword := r.PostForm.Get("new-password")
	if newPassword == "" {
		errs = append(errs, "new password is required")
	}
	if len(newPassword) > 72 {
		errs = append(errs, "new password too long")
	}

	confirmNewPassword := r.PostForm.Get("confirm-new-password")
	if confirmNewPassword == "" {
		errs = append(errs, "confirm new password is required")
	}

	if newPassword != confirmNewPassword {
		errs = append(errs, "password not match")
	}

	if len(errs) > 0 {
		return renderForm(c, "page/change_password", strings.Join(errs, "; "))
	}

	user := GetUserFromContext(r.Context())

	if err := h.accounts.ChangePassword(r.Context(), user.ID, currentPassword, newPassword); err != nil {
		if errors.Is(err, usecases.ErrInvalidCredentials) {
			return renderForm(c, "page/change_password", "invalid credentials")
		}
		if errors.Is(err, domain.ErrValidation) {
			return Error(c, ErrorCode400)
		}
		slog.ErrorContext(r.Context(), "change password", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	c.SetCookie(NewAuthCookie("", -1))
	return redirect(c, "/account/password_change/success")
}

func (h *ChangePasswordHandler) Success(c *echo.Context) error {
	ctx := c.Request().Context()
	return render(c, http.StatusOK, "page/change_password_success", &LayoutData{
		Authorized:  IsAuthorized(ctx),
		AccountName: GetUserFromContext(ctx).Name,
	})
}

type SignoutHandler struct {
	accounts usecases.AccountUsecase
}

func NewSignoutHandler(accounts usecases.AccountUsecase) *SignoutHandler {
	return &SignoutHandler{
		accounts: accounts,
	}
}

func (h *SignoutHandler) Post(c *echo.Context) error {
	cookie, err := c.Cookie(AuthCookieName)
	if err != nil {
		return redirect(c, "/")
	}

	if err := h.accounts.Signout(c.Request().Context(), cookie.Value); err != nil {
		slog.ErrorContext(c.Request().Context(), "signout", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	c.SetCookie(NewAuthCookie("", -1))
	return redirect(c, "/")
}

type AccountHandler struct {
	users usecases.UserUsecase
}

func NewAccountHandler(users usecases.UserUsecase) *AccountHandler {
	return &AccountHandler{
		users: users,
	}
}

func (h *AccountHandler) Get(c *echo.Context) error {
	ctx := c.Request().Context()
	user := GetUserFromContext(ctx)

	detail, err := h.users.Get(ctx, user.ID)
	if err != nil {
		slog.ErrorContext(ctx, "get user detail", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	return render(c, http.StatusOK, "page/account", &struct {
		LayoutData
		Privileged      bool
		PrivilegedLabel string
		TaskCount       int
		DoneCount       int
		Activities      []domain.Activity
	}{
		LayoutData: LayoutData{
			Authorized:  IsAuthorized(ctx),
			AccountName: user.Name,
		},
		Privileged:      IsPrivileged(ctx),
		PrivilegedLabel: privilegedRole(),
		TaskCount:       detail.TaskCount,
		DoneCount:       detail.DoneCount,
		Activities:      detail.Activities,
	})
}

type DeleteAccountHandler struct {
	accounts usecases.AccountUsecase
}

func NewDeleteAccountHandler(accounts usecases.AccountUsecase) *DeleteAccountHandler {
	return &DeleteAccountHandler{
		accounts: accounts,
	}
}

func (h *DeleteAccountHandler) Get(c *echo.Context) error {
	return renderForm(c, "page/delete_account", "")
}

func (h *DeleteAccountHandler) Post(c *echo.Context) error {
	r := c.Request()
	errs := make([]string, 0)

	password := r.PostForm.Get("password")
	if password == "" {
		errs = append(errs, "password is required")
	}
	if len(password) > 72 {
		errs = append(errs, "password too long")
	}

	confirmation := r.PostForm.Get("confirmation")
	if confirmation != "delete account" {
		errs = append(errs, "confirmation is required")
	}

	if len(errs) > 0 {
		return renderForm(c, "page/delete_account", strings.Join(errs, "; "))
	}

	user := GetUserFromContext(r.Context())
	if err := h.accounts.Delete(r.Context(), user.ID, password); err != nil {
		if errors.Is(err, usecases.ErrInvalidCredentials) {
			return renderForm(c, "page/delete_account", "invalid credentials")
		}
		if errors.Is(err, domain.ErrValidation) {
			return Error(c, ErrorCode400)
		}

		slog.ErrorContext(r.Context(), "delete account", slog.Any("error", err))
		return Error(c, ErrorCode500)
	}

	c.SetCookie(NewAuthCookie("", -1))
	return redirect(c, "/account/delete/success")
}

func (h *DeleteAccountHandler) Success(c *echo.Context) error {
	return render(c, http.StatusOK, "page/delete_account_success", &LayoutData{
		Authorized:  IsAuthorized(c.Request().Context()),
		AccountName: "",
	})
}
