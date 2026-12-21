package docs

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.yaml
var spec []byte

const docs = `<!doctype html><html><head><meta charset="utf-8"><title>Cosmic API</title>
<link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head>
<body><div id="ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({url:'/docs/openapi.yaml',dom_id:'#ui'})</script>
</body></html>`

func page(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(docs))
}

func specification(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	w.Write(spec)
}

func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /docs", page)
	mux.HandleFunc("GET /docs/", page)
	mux.HandleFunc("GET /docs/openapi.yaml", specification)
}
