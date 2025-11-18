package swagger

import (
    "encoding/json"
    "strings"
    "github.com/gin-gonic/gin"
)

type openAPI struct {
    OpenAPI string           `json:"openapi"`
    Info    openAPIInfo      `json:"info"`
    Servers []openAPIServer  `json:"servers"`
    Paths   map[string]any   `json:"paths"`
    Tags    []openAPITag     `json:"tags,omitempty"`
    Components openAPIComponents `json:"components,omitempty"`
}

type openAPIInfo struct {
    Title   string `json:"title"`
    Version string `json:"version"`
}

type openAPIServer struct {
    URL string `json:"url"`
}

type openAPITag struct {
    Name string `json:"name"`
}

type openAPIComponents struct {
    SecuritySchemes map[string]any `json:"securitySchemes,omitempty"`
}

func GenerateSpec(engine *gin.Engine, title, version string) ([]byte, error) {
    spec := openAPI{
        OpenAPI: "3.0.0",
        Info: openAPIInfo{Title: title, Version: version},
        Servers: []openAPIServer{{URL: "/"}},
        Paths: map[string]any{},
        Components: openAPIComponents{SecuritySchemes: map[string]any{
            "bearerAuth": map[string]any{"type": "http", "scheme": "bearer"},
        }},
    }

    tagSet := map[string]struct{}{}

    for _, r := range engine.Routes() {
        path := r.Path
        method := strings.ToLower(r.Method)
        if method == "head" || method == "options" { // skip non-primary methods
            continue
        }
        if _, ok := spec.Paths[path]; !ok {
            spec.Paths[path] = map[string]any{}
        }
        pi := spec.Paths[path].(map[string]any)
        tag := extractTag(path)
        if tag != "" {
            tagSet[tag] = struct{}{}
        }
        pi[method] = map[string]any{
            "summary": r.Handler,
            "tags":    func() []string { if tag == "" { return nil }; return []string{tag} }(),
            "responses": map[string]any{
                "200": map[string]any{"description": "OK"},
            },
        }
    }

    for t := range tagSet {
        spec.Tags = append(spec.Tags, openAPITag{Name: t})
    }

    return json.Marshal(spec)
}

func extractTag(path string) string {
    if path == "" {
        return ""
    }
    seg := strings.Split(strings.TrimPrefix(path, "/"), "/")
    if len(seg) == 0 {
        return ""
    }
    // prefer segment after version group when present
    if len(seg) >= 2 && strings.HasPrefix(seg[0], "api") {
        // e.g., api, api-v1, api, v1
        start := 1
        if strings.HasPrefix(seg[0], "api") && seg[1] == "v1" {
            start = 2
        }
        if start < len(seg) {
            return seg[start]
        }
    }
    return seg[0]
}