package dashboard

import (
	"bytes"
	"html/template"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// renderTemplate renders a layout + content template with data
func renderTemplate(layout, content string, data fiber.Map) (string, error) {
	funcMap := template.FuncMap{
		"safe": func(s string) template.HTML {
			return template.HTML(s)
		},
		"hasPermID": func(perms interface{}, id uuid.UUID) bool {
			if perms == nil {
				return false
			}
			// Type assert based on what we pass in
			switch p := perms.(type) {
			case []struct {
				ID uuid.UUID
			}:
				for _, perm := range p {
					if perm.ID == id {
						return true
					}
				}
			}
			return false
		},
	}

	tmpl, err := template.New("layout").Funcs(funcMap).Parse(layout)
	if err != nil {
		return "", err
	}

	contentTmpl, err := template.New("content").Funcs(funcMap).Parse(content)
	if err != nil {
		return "", err
	}

	var contentBuf bytes.Buffer
	if err := contentTmpl.Execute(&contentBuf, data); err != nil {
		return "", err
	}

	if data == nil {
		data = make(fiber.Map)
	}
	data["Content"] = template.HTML(contentBuf.String())

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
