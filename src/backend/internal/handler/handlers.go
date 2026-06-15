package handler

import (
	"crypto/rand"
	"errors"
	"strconv"
	"time"

	"speedtest/internal/domain"
	"speedtest/internal/middleware"
	"speedtest/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Handlers struct {
	auth         *service.AuthService
	users        *service.UserService
	speedtest    *service.SpeedTestService
	admin        *service.AdminService
	integrations *service.IntegrationService
	locales      *service.LocalesService
	geoip        *service.GeoIPService
	networks     *service.NetworkService
	shares       *service.ShareService
	iconsDir     string
}

func NewHandlers(auth *service.AuthService, users *service.UserService, speedtest *service.SpeedTestService, admin *service.AdminService, integrations *service.IntegrationService, locales *service.LocalesService, geoip *service.GeoIPService, networks *service.NetworkService, shares *service.ShareService, iconsDir string) *Handlers {
	return &Handlers{auth: auth, users: users, speedtest: speedtest, admin: admin, integrations: integrations, locales: locales, geoip: geoip, networks: networks, shares: shares, iconsDir: iconsDir}
}

func (h *Handlers) RegisterRoutes(app *fiber.App, authMw, optionalAuth fiber.Handler) {
	api := app.Group("/api/v1")

	authGroup := api.Group("/auth")
	authGroup.Get("/methods", h.GetAuthMethods)
	authGroup.Post("/register", h.Register)
	authGroup.Post("/login", h.Login)
	authGroup.Post("/email/request", h.RequestEmailOTP)
	authGroup.Post("/email/verify", h.VerifyEmailOTP)
	authGroup.Post("/email/verify-link", h.VerifyEmailMagicLink)
	authGroup.Post("/whatsapp/request", h.RequestWhatsAppOTP)
	authGroup.Post("/whatsapp/verify", h.VerifyWhatsAppOTP)
	authGroup.Post("/refresh", h.Refresh)
	authGroup.Post("/logout", authMw, h.Logout)

	speedGroup := api.Group("/speedtest")
	speedGroup.Get("/client-info", h.ClientInfo)
	speedGroup.Get("/ping", h.Ping)
	speedGroup.Get("/download", h.Download)
	speedGroup.Post("/upload", h.Upload)
	speedGroup.Post("/results", optionalAuth, h.SaveResult)
	speedGroup.Post("/results/:id/share", optionalAuth, h.CreateShare)

	api.Get("/share/settings/ttl", h.GetShareSettings)
	api.Get("/share/:token", h.GetSharedResult)
	api.Delete("/share/:token", authMw, h.RevokeShare)
	api.Get("/locales", h.GetLocales)

	historyGroup := api.Group("/history", authMw)
	historyGroup.Get("/", h.GetHistory)
	historyGroup.Get("/export", h.ExportHistory)

	usersGroup := api.Group("/users", authMw)
	usersGroup.Get("/me", h.GetProfile)
	usersGroup.Put("/me", h.UpdateProfile)
	usersGroup.Put("/me/password", h.ChangePassword)

	statsGroup := api.Group("/statistics", authMw, middleware.RequireAdminView())
	statsGroup.Get("/", h.Statistics)

	settingsGroup := api.Group("/settings", authMw, middleware.RequireAdminView())
	settingsGroup.Get("/", h.GetSettings)
	settingsGroup.Get("/integrations", h.GetIntegrations)
	settingsGroup.Put("/integrations", middleware.RequireRole(domain.RoleAdmin), h.UpdateIntegrations)
	settingsGroup.Post("/integrations/test", middleware.RequireRole(domain.RoleAdmin), h.TestIntegration)
	settingsGroup.Get("/auth", h.GetAuthSettings)
	settingsGroup.Put("/auth", middleware.RequireRole(domain.RoleAdmin), h.UpdateAuthSettings)
	settingsGroup.Get("/locales", h.GetLocalesSettings)
	settingsGroup.Put("/locales", middleware.RequireRole(domain.RoleAdmin), h.UpdateLocalesSettings)
	settingsGroup.Put("/:key", middleware.RequireRole(domain.RoleAdmin), h.UpdateSetting)

	adminGroup := api.Group("/admin", authMw, middleware.RequireAdminView())
	adminGroup.Get("/dashboard", h.Dashboard)
	adminGroup.Get("/users", h.ListUsers)
	adminGroup.Post("/users", middleware.RequireUserManagement(), h.CreateUser)
	adminGroup.Put("/users/:id", middleware.RequireUserManagement(), h.UpdateUser)
	adminGroup.Delete("/users/:id", middleware.RequireUserManagement(), h.DeleteUser)
	adminGroup.Get("/logs", h.GetAuditLogs)
	adminGroup.Get("/logs/export", h.ExportAuditLogs)
	adminGroup.Get("/history", h.AdminHistory)
	adminGroup.Get("/history/export", h.AdminExportHistory)

	networksGroup := api.Group("/admin/networks", authMw, middleware.RequireRole(domain.RoleAdmin))
	networksGroup.Get("/", h.ListNetworks)
	networksGroup.Post("/", h.CreateNetwork)
	networksGroup.Put("/:id", h.UpdateNetwork)
	networksGroup.Delete("/:id", h.DeleteNetwork)
	networksGroup.Post("/icon", h.UploadNetworkIcon)
	networksGroup.Get("/icons", h.ListNetworkIcons)
	networksGroup.Get("/geodata", h.ListGeoData)
	networksGroup.Get("/geostats", h.GeoStats)

	api.Get("/icons/:filename", h.ServeIcon)
}

func (h *Handlers) GetAuthMethods(c *fiber.Ctx) error {
	methods, err := h.integrations.GetAuthMethods(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch auth methods"})
	}
	return c.JSON(methods)
}

func (h *Handlers) Register(c *fiber.Ctx) error {
	var req struct {
		Email       string `json:"email"`
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" || req.Password == "" {
		return badRequest(c, "email and password required")
	}
	user, err := h.auth.Register(c.Context(), req.Email, req.Password, req.DisplayName)
	if errors.Is(err, service.ErrPasswordAuthNotEnabled) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "password auth disabled"})
	}
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "registration failed"})
	}
	return c.Status(fiber.StatusCreated).JSON(sanitizeUser(user))
}

func (h *Handlers) Login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	tokens, user, err := h.auth.Login(c.Context(), req.Email, req.Password, middleware.ClientIP(c))
	if errors.Is(err, service.ErrPasswordAuthNotEnabled) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "password auth disabled"})
	}
	if errors.Is(err, service.ErrTooManyAttempts) {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "too many attempts"})
	}
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
	}
	return c.JSON(fiber.Map{"tokens": tokens, "user": sanitizeUser(user)})
}

func (h *Handlers) RequestWhatsAppOTP(c *fiber.Ctx) error {
	var req struct {
		Phone string `json:"phone"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	err := h.auth.RequestWhatsAppOTP(c.Context(), req.Phone, middleware.ClientIP(c))
	if errors.Is(err, service.ErrTooManyAttempts) {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "too many attempts"})
	}
	if errors.Is(err, service.ErrWhatsAppNotConfigured) {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "whatsapp not configured"})
	}
	if errors.Is(err, service.ErrPhoneNotFound) || errors.Is(err, service.ErrWhatsAppNotEnabled) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "phone not found or whatsapp auth disabled"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to send code"})
	}
	return c.JSON(fiber.Map{"message": "code sent"})
}

func (h *Handlers) VerifyWhatsAppOTP(c *fiber.Ctx) error {
	var req struct {
		Phone string `json:"phone"`
		Code  string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	tokens, user, err := h.auth.VerifyWhatsAppOTP(c.Context(), req.Phone, req.Code, middleware.ClientIP(c))
	if errors.Is(err, service.ErrTooManyAttempts) {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "too many attempts"})
	}
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid code"})
	}
	return c.JSON(fiber.Map{"tokens": tokens, "user": sanitizeUser(user)})
}

func (h *Handlers) RequestEmailOTP(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	err := h.auth.RequestEmailOTP(c.Context(), req.Email, middleware.ClientIP(c))
	if errors.Is(err, service.ErrTooManyAttempts) {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "too many attempts"})
	}
	if errors.Is(err, service.ErrEmailNotConfigured) {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "email not configured"})
	}
	if errors.Is(err, service.ErrEmailOTPNotEnabled) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "email otp auth disabled"})
	}
	if errors.Is(err, service.ErrEmailNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "email not found"})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to send email"})
	}
	return c.JSON(fiber.Map{"message": "email sent"})
}

func (h *Handlers) VerifyEmailOTP(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	tokens, user, err := h.auth.VerifyEmailOTP(c.Context(), req.Email, req.Code, middleware.ClientIP(c))
	if errors.Is(err, service.ErrTooManyAttempts) {
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "too many attempts"})
	}
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid code"})
	}
	return c.JSON(fiber.Map{"tokens": tokens, "user": sanitizeUser(user)})
}

func (h *Handlers) VerifyEmailMagicLink(c *fiber.Ctx) error {
	var req struct {
		Token string `json:"token"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	tokens, user, err := h.auth.VerifyEmailMagicLink(c.Context(), req.Token, middleware.ClientIP(c))
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or expired link"})
	}
	return c.JSON(fiber.Map{"tokens": tokens, "user": sanitizeUser(user)})
}

func (h *Handlers) Refresh(c *fiber.Ctx) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	tokens, err := h.auth.Refresh(c.Context(), req.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid refresh token"})
	}
	return c.JSON(tokens)
}

func (h *Handlers) Logout(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	if len(token) > 7 {
		token = token[7:]
	}
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	_ = c.BodyParser(&req)
	_ = h.auth.Logout(c.Context(), token, req.RefreshToken)
	return c.JSON(fiber.Map{"message": "logged out"})
}

func (h *Handlers) ClientInfo(c *fiber.Ctx) error {
	ip := middleware.ClientIP(c)
	ipv6 := extractIPv6(c)
	info := service.ParseClientInfo(ip, ipv6, c.Get("User-Agent"), h.geoip, c.Context())
	return c.JSON(info)
}

func (h *Handlers) Ping(c *fiber.Ctx) error {
	start := time.Now()
	return c.JSON(fiber.Map{
		"ping_ms": float64(time.Since(start).Microseconds()) / 1000.0,
		"server_time": time.Now().UTC(),
	})
}

func (h *Handlers) Download(c *fiber.Ctx) error {
	sizeStr := c.Query("size", "1048576")
	size, _ := strconv.Atoi(sizeStr)
	if size <= 0 || size > 50*1024*1024 {
		size = 1048576
	}
	buf := make([]byte, size)
	_, _ = rand.Read(buf)
	c.Set("Content-Type", "application/octet-stream")
	c.Set("Cache-Control", "no-store")
	return c.Send(buf)
}

func (h *Handlers) Upload(c *fiber.Ctx) error {
	data := c.Body()
	size := len(data)
	elapsed := c.Query("elapsed", "1")
	elapsedSec, _ := strconv.ParseFloat(elapsed, 64)
	if elapsedSec <= 0 {
		elapsedSec = 1
	}
	mbps := (float64(size) * 8) / (elapsedSec * 1_000_000)
	return c.JSON(fiber.Map{
		"bytes_received": size,
		"upload_mbps":    mbps,
	})
}

func (h *Handlers) SaveResult(c *fiber.Ctx) error {
	var req domain.TestResult
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	req.ClientIP = middleware.ClientIP(c)
	if req.UserAgent == "" {
		req.UserAgent = c.Get("User-Agent")
	}
	if req.Browser == "" || req.OS == "" {
		info := service.ParseClientInfo(req.ClientIP, req.ClientIPv6, req.UserAgent, h.geoip, c.Context())
		req.Browser = info.Browser
		req.OS = info.OS
		if req.ASN == "" {
			req.ASN = info.ASN
		}
		if req.ISP == "" {
			req.ISP = info.ISP
		}
		if req.Location == "" {
			req.Location = info.Location
		}
	}
	if user := middleware.GetUser(c); user != nil {
		req.UserID = &user.ID
	}
	if err := h.speedtest.SaveResult(c.Context(), &req); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save result"})
	}
	return c.Status(fiber.StatusCreated).JSON(req)
}

func (h *Handlers) GetHistory(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	limit, offset := pagination(c)
	tests, err := h.speedtest.GetHistory(c.Context(), user.ID, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch history"})
	}
	return c.JSON(tests)
}

func (h *Handlers) ExportHistory(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	csv, err := h.speedtest.ExportCSV(c.Context(), &user.ID, 10000)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "export failed"})
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=history.csv")
	return c.SendString(csv)
}

func (h *Handlers) GetProfile(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	profile, err := h.users.GetProfile(c.Context(), user.ID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(sanitizeUser(profile))
}

func (h *Handlers) UpdateProfile(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	var req struct {
		DisplayName string `json:"display_name"`
		FirstName   string `json:"first_name"`
		LastName    string `json:"last_name"`
		Phone       string `json:"phone"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	profile, err := h.users.UpdateProfile(c.Context(), user.ID, req.DisplayName, req.FirstName, req.LastName, req.Phone)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "update failed"})
	}
	return c.JSON(sanitizeUser(profile))
}

func (h *Handlers) ChangePassword(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if err := h.auth.ChangePassword(c.Context(), user.ID, req.OldPassword, req.NewPassword); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "password change failed"})
	}
	return c.JSON(fiber.Map{"message": "password updated"})
}

func (h *Handlers) Statistics(c *fiber.Ctx) error {
	stats, err := h.admin.Dashboard(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch statistics"})
	}
	return c.JSON(stats)
}

func (h *Handlers) GetSettings(c *fiber.Ctx) error {
	settings, err := h.admin.GetSettings(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch settings"})
	}
	return c.JSON(settings)
}

func (h *Handlers) UpdateSetting(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	var req struct {
		Value       string `json:"value"`
		Description string `json:"description"`
	}
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if err := h.admin.UpdateSetting(c.Context(), user, c.Params("key"), req.Value, req.Description, middleware.ClientIP(c)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "update failed"})
	}
	return c.JSON(fiber.Map{"message": "setting updated"})
}

func (h *Handlers) GetIntegrations(c *fiber.Ctx) error {
	cfg, err := h.integrations.Get(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch integrations"})
	}
	return c.JSON(cfg)
}

func (h *Handlers) UpdateIntegrations(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	var req domain.IntegrationsConfig
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if err := h.integrations.Update(c.Context(), user, req, middleware.ClientIP(c)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "update failed"})
	}
	cfg, _ := h.integrations.Get(c.Context())
	return c.JSON(cfg)
}

func (h *Handlers) GetAuthSettings(c *fiber.Ctx) error {
	cfg, err := h.integrations.GetAuthSettings(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch auth settings"})
	}
	return c.JSON(cfg)
}

func (h *Handlers) UpdateAuthSettings(c *fiber.Ctx) error {
	user := middleware.GetUser(c)
	var req domain.AuthSettings
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if err := h.integrations.UpdateAuthSettings(c.Context(), user, req, middleware.ClientIP(c)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "update failed"})
	}
	cfg, _ := h.integrations.GetAuthSettings(c.Context())
	return c.JSON(cfg)
}

func (h *Handlers) TestIntegration(c *fiber.Ctx) error {
	var req domain.IntegrationTestRequest
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Type == "" {
		return badRequest(c, "integration type required")
	}
	result, err := h.integrations.Test(c.Context(), req)
	if errors.Is(err, service.ErrIntegrationTarget) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "укажите получателя для теста",
		})
	}
	if errors.Is(err, service.ErrIntegrationUnknown) {
		return badRequest(c, "unknown integration type")
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "test failed",
		})
	}
	status := fiber.StatusOK
	if !result.Success {
		status = fiber.StatusBadRequest
	}
	return c.Status(status).JSON(result)
}

func (h *Handlers) Dashboard(c *fiber.Ctx) error {
	stats, err := h.admin.Dashboard(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch dashboard"})
	}
	return c.JSON(stats)
}

func (h *Handlers) ListUsers(c *fiber.Ctx) error {
	limit, offset := pagination(c)
	users, err := h.users.ListUsers(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list users"})
	}
	result := make([]fiber.Map, 0, len(users))
	for _, u := range users {
		result = append(result, sanitizeUser(&u))
	}
	return c.JSON(result)
}

func (h *Handlers) CreateUser(c *fiber.Ctx) error {
	actor := middleware.GetUser(c)
	var req userRequestBody
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	if req.Email == "" {
		return badRequest(c, "email required")
	}
	user, err := h.users.CreateUser(c.Context(), actor, req.toInput(), middleware.ClientIP(c))
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "create failed"})
	}
	return c.Status(fiber.StatusCreated).JSON(sanitizeUser(user))
}

func (h *Handlers) UpdateUser(c *fiber.Ctx) error {
	actor := middleware.GetUser(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid user id")
	}
	var req userRequestBody
	if err := c.BodyParser(&req); err != nil {
		return badRequest(c, "invalid request body")
	}
	user, err := h.users.UpdateUser(c.Context(), actor, id, req.toInput(), middleware.ClientIP(c))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "update failed"})
	}
	return c.JSON(sanitizeUser(user))
}

func (h *Handlers) DeleteUser(c *fiber.Ctx) error {
	actor := middleware.GetUser(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return badRequest(c, "invalid user id")
	}
	if err := h.users.DeleteUser(c.Context(), actor, id, middleware.ClientIP(c)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "delete failed"})
	}
	return c.JSON(fiber.Map{"message": "user deleted"})
}

func (h *Handlers) GetAuditLogs(c *fiber.Ctx) error {
	limit, offset := pagination(c)
	logs, err := h.admin.GetAuditLogs(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch logs"})
	}
	return c.JSON(logs)
}

func (h *Handlers) ExportAuditLogs(c *fiber.Ctx) error {
	csv, err := h.admin.ExportAuditCSV(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "export failed"})
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=audit_logs.csv")
	return c.SendString(csv)
}

func (h *Handlers) AdminHistory(c *fiber.Ctx) error {
	limit, offset := pagination(c)
	tests, err := h.speedtest.GetAllHistory(c.Context(), limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch history"})
	}
	return c.JSON(tests)
}

func (h *Handlers) AdminExportHistory(c *fiber.Ctx) error {
	csv, err := h.speedtest.ExportCSV(c.Context(), nil, 10000)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "export failed"})
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=all_history.csv")
	return c.SendString(csv)
}

func sanitizeUser(u *domain.User) fiber.Map {
	return fiber.Map{
		"id":                    u.ID,
		"email":                 u.Email,
		"display_name":          u.DisplayName,
		"first_name":            u.FirstName,
		"last_name":             u.LastName,
		"phone":                 u.Phone,
		"department":            u.Department,
		"position":              u.Position,
		"notes":                 u.Notes,
		"whatsapp_auth_enabled": u.WhatsAppAuthEnabled,
		"role":                  u.Role,
		"is_active":             u.IsActive,
		"created_at":            u.CreatedAt,
		"updated_at":            u.UpdatedAt,
	}
}

type userRequestBody struct {
	Email               string      `json:"email"`
	Password            string      `json:"password"`
	DisplayName         string      `json:"display_name"`
	FirstName           string      `json:"first_name"`
	LastName            string      `json:"last_name"`
	Phone               string      `json:"phone"`
	Department          string      `json:"department"`
	Position            string      `json:"position"`
	Notes               string      `json:"notes"`
	WhatsAppAuthEnabled *bool       `json:"whatsapp_auth_enabled"`
	Role                domain.Role `json:"role"`
	IsActive            *bool       `json:"is_active"`
}

func (r userRequestBody) toInput() service.UserUpdateInput {
	return service.UserUpdateInput{
		Email:               r.Email,
		Password:            r.Password,
		DisplayName:         r.DisplayName,
		FirstName:           r.FirstName,
		LastName:            r.LastName,
		Phone:               r.Phone,
		Department:          r.Department,
		Position:            r.Position,
		Notes:               r.Notes,
		WhatsAppAuthEnabled: r.WhatsAppAuthEnabled,
		Role:                r.Role,
		IsActive:            r.IsActive,
	}
}

func pagination(c *fiber.Ctx) (int, int) {
	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func badRequest(c *fiber.Ctx, msg string) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": msg})
}

func Health(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok"})
}
