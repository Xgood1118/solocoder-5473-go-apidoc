package renderer

import (
	"fmt"
	"strings"

	"github.com/yourteam/apidoc/internal/openapi"
)

type PostmanCollection struct {
	Info PostmanInfo `json:"info"`
	Item []PostmanItem `json:"item"`
}

type PostmanInfo struct {
	Name        string `json:"name"`
	Schema      string `json:"schema"`
	Description string `json:"description,omitempty"`
}

type PostmanItem struct {
	Name    string          `json:"name"`
	Request PostmanRequest  `json:"request"`
	Item    []PostmanItem   `json:"item,omitempty"`
}

type PostmanRequest struct {
	Method      string               `json:"method"`
	URL         PostmanURL           `json:"url"`
	Description string               `json:"description,omitempty"`
	Headers     []PostmanHeader      `json:"header,omitempty"`
	Body        *PostmanBody         `json:"body,omitempty"`
}

type PostmanURL struct {
	Raw  string   `json:"raw"`
	Host []string `json:"host"`
	Path []string `json:"path"`
}

type PostmanHeader struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Type  string `json:"type,omitempty"`
}

type PostmanBody struct {
	Mode string               `json:"mode"`
	Raw  string               `json:"raw,omitempty"`
}

func ToPostmanCollection(doc *openapi.OpenAPI) *PostmanCollection {
	resolver := NewRefResolver(nil)
	if doc.Components != nil {
		resolver = NewRefResolver(doc.Components.Schemas)
	}
	resolved := resolver.ResolveAll(doc)

	collection := &PostmanCollection{
		Info: PostmanInfo{
			Name:        doc.Info.Title,
			Schema:      "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
			Description: doc.Info.Description,
		},
		Item: make([]PostmanItem, 0),
	}

	baseURL := ""
	if len(doc.Servers) > 0 {
		baseURL = doc.Servers[0].URL
	}

	tagGroups := make(map[string][]PostmanItem)
	untagged := make([]PostmanItem, 0)

	for path, pathItem := range resolved.Paths {
		methods := []struct {
			method string
			op     *openapi.Operation
		}{
			{"GET", pathItem.Get},
			{"POST", pathItem.Post},
			{"PUT", pathItem.Put},
			{"DELETE", pathItem.Delete},
			{"PATCH", pathItem.Patch},
			{"HEAD", pathItem.Head},
			{"OPTIONS", pathItem.Options},
		}

		for _, m := range methods {
			if m.op == nil {
				continue
			}

			item := buildPostmanItem(baseURL, path, m.method, m.op)

			if len(m.op.Tags) > 0 {
				for _, tag := range m.op.Tags {
					tagGroups[tag] = append(tagGroups[tag], item)
				}
			} else {
				untagged = append(untagged, item)
			}
		}
	}

	for tag, items := range tagGroups {
		collection.Item = append(collection.Item, PostmanItem{
			Name: tag,
			Item: items,
		})
	}

	collection.Item = append(collection.Item, untagged...)

	return collection
}

func buildPostmanItem(baseURL, path, method string, op *openapi.Operation) PostmanItem {
	fullPath := baseURL + path
	rawURL := fullPath
	if !strings.HasPrefix(rawURL, "http") {
		rawURL = "{{base_url}}" + path
	}

	url := parsePostmanURL(rawURL)

	name := op.Summary
	if name == "" {
		name = fmt.Sprintf("%s %s", method, path)
	}

	item := PostmanItem{
		Name: name,
		Request: PostmanRequest{
			Method:      method,
			URL:         url,
			Description: op.Description,
			Headers:     make([]PostmanHeader, 0),
		},
	}

	item.Request.Headers = append(item.Request.Headers, PostmanHeader{
		Key:   "Content-Type",
		Value: "application/json",
		Type:  "text",
	})

	if op.RequestBody != nil && op.RequestBody.Content != nil {
		if mt, ok := op.RequestBody.Content["application/json"]; ok && mt.Schema != nil {
			example := generateExampleJSON(mt.Schema)
			item.Request.Body = &PostmanBody{
				Mode: "raw",
				Raw:  example,
			}
		}
	}

	return item
}

func parsePostmanURL(raw string) PostmanURL {
	host := []string{"{{base_url}}"}
	pathParts := []string{}

	if strings.HasPrefix(raw, "http") {
		parts := strings.SplitN(raw, "://", 2)
		if len(parts) == 2 {
			rest := parts[1]
			pathIdx := strings.Index(rest, "/")
			if pathIdx > 0 {
				host = []string{rest[:pathIdx]}
				path := rest[pathIdx+1:]
				if path != "" {
					pathParts = strings.Split(path, "/")
				}
			} else {
				host = []string{rest}
			}
		}
	} else {
		path := strings.TrimPrefix(raw, "{{base_url}}")
		path = strings.TrimPrefix(path, "/")
		if path != "" {
			pathParts = strings.Split(path, "/")
		}
	}

	return PostmanURL{
		Raw:  raw,
		Host: host,
		Path: pathParts,
	}
}

func generateExampleJSON(schema *openapi.Schema) string {
	data := generateExample(schema)
	b, _ := ToJSON(data)
	return string(b)
}

func generateExample(schema *openapi.Schema) interface{} {
	if schema == nil {
		return nil
	}

	if len(schema.Enum) > 0 {
		return schema.Enum[0]
	}

	switch schema.Type {
	case "object":
		obj := make(map[string]interface{})
		if schema.Properties != nil {
			for name, prop := range schema.Properties {
				obj[name] = generateExample(prop)
			}
		}
		return obj
	case "array":
		arr := make([]interface{}, 1)
		arr[0] = generateExample(schema.Items)
		return arr
	case "string":
		if schema.Format == "date-time" || schema.Format == "datetime" {
			return "2024-01-01T12:00:00Z"
		}
		if schema.Format == "date" {
			return "2024-01-01"
		}
		if schema.Format == "email" {
			return "example@email.com"
		}
		return "string"
	case "integer":
		if schema.Format == "int64" {
			return int64(1234567890)
		}
		return 123
	case "number":
		return 123.45
	case "boolean", "bool":
		return true
	default:
		return nil
	}
}
