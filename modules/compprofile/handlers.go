package compprofile

import (
	"bytes"
	"html/template"
	"io/fs"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/septiandk/ysa-go/modules/auth"
	"github.com/septiandk/ysa-go/web"
)

type Handlers struct {
	svc     *Service
	authSvc *auth.Service
	views   fs.FS
}

func NewHandlers(svc *Service, authSvc *auth.Service) *Handlers {
	views, err := fs.Sub(web.ViewFiles, "views")
	if err != nil {
		log.Printf("Warning: could not load view files: %v", err)
	}
	return &Handlers{svc: svc, authSvc: authSvc, views: views}
}

// API Handlers

func (h *Handlers) HandleAPIGetProfile(c *fiber.Ctx) error {
	profile, err := h.svc.GetProfile(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to get profile"})
	}
	return c.JSON(profile)
}

func (h *Handlers) HandleAPIUpdateProfile(c *fiber.Ctx) error {
	var profile CompanyProfile
	if err := c.BodyParser(&profile); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": true, "message": "Invalid request"})
	}
	if err := h.svc.SaveProfile(c.Context(), &profile); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": true, "message": "Failed to save profile"})
	}
	return c.JSON(fiber.Map{"message": "Profile updated successfully"})
}

// Web Handlers

func (h *Handlers) HandleCompanyPage(c *fiber.Ctx) error {
	userID, _ := c.Locals("userID").(uuid.UUID)
	user, _ := h.authSvc.GetUserByID(c.Context(), userID)
	profile, _ := h.svc.GetProfile(c.Context())

	return h.render(c, "compprofile/edit.html", fiber.Map{
		"Title":   "Company Profile",
		"User":    user,
		"Profile": profile,
		"Active":  "company",
		"Flash":   c.Query("flash"),
		"Error":   c.Query("error"),
	})
}

func (h *Handlers) HandleCompanySaveSubmit(c *fiber.Ctx) error {
	existing, _ := h.svc.GetProfile(c.Context())

	profile := &CompanyProfile{
		ID:             existing.ID,
		Name:           c.FormValue("name"),
		Description:    c.FormValue("description"),
		Address:        c.FormValue("address"),
		Phone:          c.FormValue("phone"),
		Email:          c.FormValue("email"),
		Website:        c.FormValue("website"),
		LogoURL:        c.FormValue("logo_url"),
		PrimaryColor:   c.FormValue("primary_color"),
		SecondaryColor: c.FormValue("secondary_color"),
	}

	if err := h.svc.SaveProfile(c.Context(), profile); err != nil {
		return c.Redirect("/dashboard/company?error=Failed+to+save+profile")
	}
	return c.Redirect("/dashboard/company?flash=Profile+saved+successfully")
}

func (h *Handlers) render(c *fiber.Ctx, tmplName string, data fiber.Map) error {
	if h.views == nil {
		return c.Status(500).SendString("Views not loaded")
	}

	layoutBytes, _ := fs.ReadFile(h.views, "layouts/base.html")
	tmplBytes, err := fs.ReadFile(h.views, tmplName)
	if err != nil {
		return c.Status(500).SendString("Template not found: " + tmplName)
	}

	funcMap := template.FuncMap{
		"safe": func(s string) template.HTML { return template.HTML(s) },
	}
	tmpl, err := template.New("layout").Funcs(funcMap).Parse(string(layoutBytes))
	if err != nil {
		return c.Status(500).SendString("Layout parse error: " + err.Error())
	}
	contentTmpl, err := template.New("content").Funcs(funcMap).Parse(string(tmplBytes))
	if err != nil {
		return c.Status(500).SendString("Template parse error: " + err.Error())
	}
	var contentBuf bytes.Buffer
	if err := contentTmpl.Execute(&contentBuf, data); err != nil {
		return c.Status(500).SendString("Template exec error: " + err.Error())
	}
	if data == nil {
		data = make(fiber.Map)
	}
	data["Content"] = template.HTML(contentBuf.String())
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return c.Status(500).SendString("Layout exec error: " + err.Error())
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Status(http.StatusOK).SendString(buf.String())
}
