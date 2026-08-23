package platform

import (
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{"error": true, "message": message})
}

// ---- Modules ----

func (h *Handler) ListModules(c *fiber.Ctx) error {
	return c.JSON(ModuleRegistry)
}

// ---- Packages ----

type packageRequest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	DurationDays   int      `json:"durationDays"`
	Modules        []string `json:"modules"`
	IsActive       bool     `json:"isActive"`
	IsDefaultTrial bool     `json:"isDefaultTrial"`
}

func (h *Handler) ListPackages(c *fiber.Ctx) error {
	packages, err := h.service.ListPackages()
	if err != nil {
		return fail(c, fiber.StatusInternalServerError, "Failed to fetch packages: "+err.Error())
	}
	if packages == nil {
		packages = []*Package{}
	}
	return c.JSON(packages)
}

func (h *Handler) CreatePackage(c *fiber.Ctx) error {
	var req packageRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid request body")
	}

	p := &Package{
		Name:           req.Name,
		Description:    req.Description,
		DurationDays:   req.DurationDays,
		Modules:        req.Modules,
		IsActive:       req.IsActive,
		IsDefaultTrial: req.IsDefaultTrial,
	}

	if err := h.service.CreatePackage(p); err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(p)
}

func (h *Handler) UpdatePackage(c *fiber.Ctx) error {
	id := c.Params("id")
	existing, err := h.service.GetPackage(id)
	if err != nil {
		return fail(c, fiber.StatusNotFound, "Package not found")
	}

	var req packageRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid request body")
	}

	existing.Name = req.Name
	existing.Description = req.Description
	existing.DurationDays = req.DurationDays
	existing.Modules = req.Modules
	existing.IsActive = req.IsActive
	existing.IsDefaultTrial = req.IsDefaultTrial

	if err := h.service.UpdatePackage(existing); err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(existing)
}

func (h *Handler) DeletePackage(c *fiber.Ctx) error {
	if err := h.service.DeletePackage(c.Params("id")); err != nil {
		return fail(c, fiber.StatusInternalServerError, "Failed to delete package: "+err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ---- Tenants ----

func (h *Handler) ListTenants(c *fiber.Ctx) error {
	tenants, err := h.service.ListTenants()
	if err != nil {
		return fail(c, fiber.StatusInternalServerError, "Failed to fetch tenants: "+err.Error())
	}
	if tenants == nil {
		tenants = []*Tenant{}
	}
	return c.JSON(tenants)
}

// ---- Accounts ----

type createAccountRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	TenantID  string `json:"tenantId"`
	PackageID string `json:"packageId"`
}

type updateAccountRequest struct {
	Name      string `json:"name"`
	PackageID string `json:"packageId"`
}

func (h *Handler) ListAccounts(c *fiber.Ctx) error {
	accounts, err := h.service.ListAccounts()
	if err != nil {
		return fail(c, fiber.StatusInternalServerError, "Failed to fetch accounts: "+err.Error())
	}
	if accounts == nil {
		accounts = []*Account{}
	}
	return c.JSON(accounts)
}

func (h *Handler) CreateAccount(c *fiber.Ctx) error {
	var req createAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid request body")
	}
	if req.Email == "" || req.Password == "" || req.Name == "" {
		return fail(c, fiber.StatusBadRequest, "Email, password, and name are required")
	}

	account, err := h.service.CreateAccount(req.Email, req.Password, req.Name, req.Role, req.TenantID, req.PackageID)
	if err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(account)
}

func (h *Handler) UpdateAccount(c *fiber.Ctx) error {
	var req updateAccountRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid request body")
	}

	account, err := h.service.UpdateAccount(c.Params("id"), req.Name, req.PackageID)
	if err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(account)
}

func (h *Handler) RenewAccount(c *fiber.Ctx) error {
	account, err := h.service.Renew(c.Params("id"))
	if err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(account)
}

func (h *Handler) DeleteAccount(c *fiber.Ctx) error {
	if err := h.service.DeleteAccount(c.Params("id")); err != nil {
		return fail(c, fiber.StatusInternalServerError, "Failed to delete account: "+err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// ---- Google Sign-In ----

type googleSignInRequest struct {
	Credential string `json:"credential"`
}

func (h *Handler) GoogleSignIn(c *fiber.Ctx) error {
	var req googleSignInRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid request body")
	}
	if req.Credential == "" {
		return fail(c, fiber.StatusBadRequest, "credential is required")
	}

	user, token, isNewUser, err := h.service.SignInWithGoogle(req.Credential)
	if err != nil {
		return fail(c, fiber.StatusUnauthorized, err.Error())
	}

	return c.JSON(fiber.Map{
		"token": token,
		"user": fiber.Map{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		},
		"isNewUser": isNewUser,
	})
}
