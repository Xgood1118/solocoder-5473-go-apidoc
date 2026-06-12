package renderer

import (
	"encoding/json"
	"strings"

	"github.com/yourteam/apidoc/internal/openapi"
)

type RefResolver struct {
	schemas map[string]*openapi.Schema
}

func NewRefResolver(schemas map[string]*openapi.Schema) *RefResolver {
	return &RefResolver{schemas: schemas}
}

func (r *RefResolver) ResolveAll(doc *openapi.OpenAPI) *openapi.OpenAPI {
	if doc.Components == nil || doc.Components.Schemas == nil {
		return doc
	}

	r.schemas = doc.Components.Schemas

	resolved := &openapi.OpenAPI{
		OpenAPI: doc.OpenAPI,
		Info:    doc.Info,
		Servers: doc.Servers,
		Tags:    doc.Tags,
		Paths:   make(map[string]openapi.PathItem),
	}

	for path, item := range doc.Paths {
		newItem := openapi.PathItem{
			Ref:         item.Ref,
			Summary:     item.Summary,
			Description: item.Description,
			Servers:     item.Servers,
			Parameters:  r.resolveParameters(item.Parameters),
		}
		if item.Get != nil {
			newItem.Get = r.resolveOperation(item.Get)
		}
		if item.Post != nil {
			newItem.Post = r.resolveOperation(item.Post)
		}
		if item.Put != nil {
			newItem.Put = r.resolveOperation(item.Put)
		}
		if item.Delete != nil {
			newItem.Delete = r.resolveOperation(item.Delete)
		}
		if item.Patch != nil {
			newItem.Patch = r.resolveOperation(item.Patch)
		}
		if item.Head != nil {
			newItem.Head = r.resolveOperation(item.Head)
		}
		if item.Options != nil {
			newItem.Options = r.resolveOperation(item.Options)
		}
		resolved.Paths[path] = newItem
	}

	return resolved
}

func (r *RefResolver) resolveOperation(op *openapi.Operation) *openapi.Operation {
	resolved := &openapi.Operation{
		Tags:        op.Tags,
		Summary:     op.Summary,
		Description: op.Description,
		OperationID: op.OperationID,
		Deprecated:  op.Deprecated,
		Security:    op.Security,
		Servers:     op.Servers,
		Parameters:  r.resolveParameters(op.Parameters),
		Responses:   make(map[string]openapi.Response),
	}

	if op.RequestBody != nil {
		resolved.RequestBody = r.resolveRequestBody(op.RequestBody)
	}

	for status, resp := range op.Responses {
		resolved.Responses[status] = r.resolveResponse(resp)
	}

	return resolved
}

func (r *RefResolver) resolveParameters(params []openapi.Parameter) []openapi.Parameter {
	if params == nil {
		return nil
	}

	resolved := make([]openapi.Parameter, len(params))
	for i, p := range params {
		resolved[i] = openapi.Parameter{
			Name:            p.Name,
			In:              p.In,
			Description:     p.Description,
			Required:        p.Required,
			Deprecated:      p.Deprecated,
			AllowEmptyValue: p.AllowEmptyValue,
			Schema:          r.resolveSchema(p.Schema, make(map[string]bool)),
		}
	}
	return resolved
}

func (r *RefResolver) resolveRequestBody(body *openapi.RequestBody) *openapi.RequestBody {
	resolved := &openapi.RequestBody{
		Description: body.Description,
		Required:    body.Required,
		Content:     make(map[string]openapi.MediaType),
	}

	for k, v := range body.Content {
		resolved.Content[k] = openapi.MediaType{
			Schema:   r.resolveSchema(v.Schema, make(map[string]bool)),
			Example:  v.Example,
			Examples: v.Examples,
		}
	}

	return resolved
}

func (r *RefResolver) resolveResponse(resp openapi.Response) openapi.Response {
	resolved := openapi.Response{
		Description: resp.Description,
		Headers:     resp.Headers,
		Content:     make(map[string]openapi.MediaType),
	}

	for k, v := range resp.Content {
		resolved.Content[k] = openapi.MediaType{
			Schema:   r.resolveSchema(v.Schema, make(map[string]bool)),
			Example:  v.Example,
			Examples: v.Examples,
		}
	}

	return resolved
}

func (r *RefResolver) resolveSchema(s *openapi.Schema, visited map[string]bool) *openapi.Schema {
	if s == nil {
		return nil
	}

	if s.Ref != "" {
		refName := strings.TrimPrefix(s.Ref, "#/components/schemas/")
		if visited[refName] {
			return &openapi.Schema{Type: "object", Description: "[Circular Reference]"}
		}
		visited[refName] = true
		if schema, ok := r.schemas[refName]; ok {
			return r.resolveSchema(schema, visited)
		}
		return s
	}

	resolved := &openapi.Schema{
		Type:                 s.Type,
		Format:               s.Format,
		Description:          s.Description,
		Default:              s.Default,
		Required:             s.Required,
		Enum:                 s.Enum,
		Min:                  s.Min,
		Max:                  s.Max,
		MinLength:            s.MinLength,
		MaxLength:            s.MaxLength,
		AdditionalProperties: r.resolveSchema(s.AdditionalProperties, copyMap(visited)),
	}

	if s.Properties != nil {
		resolved.Properties = make(map[string]*openapi.Schema)
		for k, v := range s.Properties {
			resolved.Properties[k] = r.resolveSchema(v, copyMap(visited))
		}
	}

	if s.Items != nil {
		resolved.Items = r.resolveSchema(s.Items, copyMap(visited))
	}

	return resolved
}

func copyMap(m map[string]bool) map[string]bool {
	cp := make(map[string]bool)
	for k, v := range m {
		cp[k] = v
	}
	return cp
}

func ToJSON(v interface{}) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
