package docs

import (
	"embed"
	"net/http"
)

//go:embed openapi_auth.yaml openapi_api.yaml
var specs embed.FS

// SwaggerHandler serves Swagger UI for a given spec file.
// specFile is "openapi_auth.yaml" or "openapi_api.yaml".
func SwaggerHandler(specFile string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Serve the raw YAML if requested.
		if r.URL.Query().Get("spec") == "true" {
			data, err := specs.ReadFile(specFile)
			if err != nil {
				http.Error(w, "spec not found", http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/x-yaml")
			w.Write(data)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(swaggerHTML(r.URL.Path)))
	}
}

func swaggerHTML(basePath string) string {
	return `<!DOCTYPE html>
<html>
<head>
  <title>Discipline API Docs</title>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({
      url: "` + basePath + `?spec=true",
      dom_id: '#swagger-ui',
      presets: [
        SwaggerUIBundle.presets.apis,
        SwaggerUIBundle.SwaggerUIStandalonePreset
      ],
      layout: "BaseLayout"
    });
  </script>
</body>
</html>`
}
