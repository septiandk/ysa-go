package auth

import (
	"errors"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/septiandk/ysa-go/web"
)

// Handlers holds auth HTTP handlers
type Handlers struct {
	service *Service
	views   fs.FS
}

// NewHandlers creates new auth handlers
func NewHandlers(service *Service) *Handlers {
	views, err := fs.Sub(web.ViewFiles, "views")
	if err != nil {
		log.Printf("Warning: could not load view files: %v", err)
	}
	return &Handlers{service: service, views: views}
}

// --- API Handlers ---

func (h *Handlers) HandleAPIRegister(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Name, email, and password are required",
		})
	}

	user, err := h.service.Register(c.Context(), req)
	if err != nil {
		if errors.Is(err, ErrEmailTaken) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Registration failed",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User registered successfully",
		"user": fiber.Map{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

func (h *Handlers) HandleAPILogin(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   true,
			"message": "Invalid request body",
		})
	}

	token, _, err := h.service.Login(c.Context(), req)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   true,
				"message": err.Error(),
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   true,
			"message": "Login failed",
		})
	}

	return c.JSON(token)
}

func (h *Handlers) HandleAPIMe(c *fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uuid.UUID)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   true,
			"message": "Authentication required",
		})
	}

	user, err := h.service.GetUserByID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   true,
			"message": "User not found",
		})
	}

	return c.JSON(user)
}

// --- Web Page Handlers ---

func (h *Handlers) HandleLoginPage(c *fiber.Ctx) error {
	// If already logged in, redirect to dashboard
	if c.Cookies("ysa_token") != "" {
		return c.Redirect("/dashboard")
	}
	return h.renderHTML(c, "auth/login.html", fiber.Map{
		"Title": "Login",
		"Error": c.Query("error"),
	})
}

func (h *Handlers) HandleLoginSubmit(c *fiber.Ctx) error {
	req := LoginRequest{
		Email:    c.FormValue("email"),
		Password: c.FormValue("password"),
	}

	token, _, err := h.service.Login(c.Context(), req)
	if err != nil {
		return h.renderHTML(c, "auth/login.html", fiber.Map{
			"Title": "Login",
			"Error": "Invalid email or password",
			"Email": req.Email,
		})
	}

	// Set HTTP-only cookie
	c.Cookie(&fiber.Cookie{
		Name:     "ysa_token",
		Value:    token.Token,
		Expires:  time.Unix(token.ExpiresAt, 0),
		HTTPOnly: true,
		SameSite: "Lax",
		Path:     "/",
	})

	return c.Redirect("/dashboard")
}

func (h *Handlers) HandleRegisterPage(c *fiber.Ctx) error {
	return h.renderHTML(c, "auth/register.html", fiber.Map{
		"Title": "Register",
	})
}

func (h *Handlers) HandleRegisterSubmit(c *fiber.Ctx) error {
	req := RegisterRequest{
		Name:     c.FormValue("name"),
		Email:    c.FormValue("email"),
		Password: c.FormValue("password"),
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		return h.renderHTML(c, "auth/register.html", fiber.Map{
			"Title": "Register",
			"Error": "All fields are required",
			"Name":  req.Name,
			"Email": req.Email,
		})
	}

	_, err := h.service.Register(c.Context(), req)
	if err != nil {
		return h.renderHTML(c, "auth/register.html", fiber.Map{
			"Title": "Register",
			"Error": err.Error(),
			"Name":  req.Name,
			"Email": req.Email,
		})
	}

	return c.Redirect("/login?registered=true")
}

func (h *Handlers) HandleLogout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:    "ysa_token",
		Value:   "",
		Expires: time.Now().Add(-1 * time.Hour),
		Path:    "/",
	})
	return c.Redirect("/login")
}

// renderHTML renders an HTML template from embedded views
func (h *Handlers) renderHTML(c *fiber.Ctx, template string, data fiber.Map) error {
	if h.views == nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Views not loaded")
	}

	// Read layout
	layoutBytes, err := fs.ReadFile(h.views, "layouts/base.html")
	if err != nil {
		layoutBytes = []byte("{{.Content}}")
	}

	// For auth pages, use auth layout
	if template == "auth/login.html" || template == "auth/register.html" {
		authLayout, err := fs.ReadFile(h.views, "layouts/auth.html")
		if err == nil {
			layoutBytes = authLayout
		}
	}

	// Read template
	tmplBytes, err := fs.ReadFile(h.views, template)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Template not found: " + template)
	}

	// Simple template rendering using html/template
	htmlTmpl, err := parseTemplate(string(layoutBytes), string(tmplBytes), data)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Template error: " + err.Error())
	}

	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Status(http.StatusOK).SendString(htmlTmpl)
}
