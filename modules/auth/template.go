package auth

import (
	"bytes"
	"html/template"

	"github.com/gofiber/fiber/v2"
)

// parseTemplate renders a layout + content template with data
func parseTemplate(layout, content string, data fiber.Map) (string, error) {
	// Create template with custom functions
	funcMap := template.FuncMap{
		"safe": func(s string) template.HTML {
			return template.HTML(s)
		},
	}

	tmpl, err := template.New("layout").Funcs(funcMap).Parse(layout)
	if err != nil {
		return "", err
	}

	// Parse content as a nested template
	contentTmpl, err := template.New("content").Funcs(funcMap).Parse(content)
	if err != nil {
		return "", err
	}

	// Render content first
	var contentBuf bytes.Buffer
	if err := contentTmpl.Execute(&contentBuf, data); err != nil {
		return "", err
	}

	// Add rendered content to data
	if data == nil {
		data = make(fiber.Map)
	}
	data["Content"] = template.HTML(contentBuf.String())

	// Render layout
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
