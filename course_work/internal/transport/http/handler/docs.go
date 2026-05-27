package handler

import (
	_ "embed"

	"github.com/gofiber/fiber/v2"
)

//go:embed openapi.yaml
var openAPIDocument []byte

type DocsHandler struct{}

func NewDocsHandler() *DocsHandler {
	return &DocsHandler{}
}

func (h *DocsHandler) Index(c *fiber.Ctx) error {
	c.Type("html")

	return c.SendString(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>Job Platform API Docs</title>
</head>
<body>
  <h1>Job Platform API Docs</h1>
  <p>OpenAPI document: <a href="/docs/openapi.yaml">/docs/openapi.yaml</a></p>
</body>
</html>`)
}

func (h *DocsHandler) OpenAPI(c *fiber.Ctx) error {
	c.Type("yaml")
	return c.Send(openAPIDocument)
}
