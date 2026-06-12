package openapi

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/yourteam/apidoc/internal/model"
)

type OpenAPI struct {
	OpenAPI    string                 `json:"openapi" yaml:"openapi"`
	Info       Info                   `json:"info" yaml:"info"`
	Servers    []Server               `json:"servers,omitempty" yaml:"servers,omitempty"`
	Paths      map[string]PathItem    `json:"paths" yaml:"paths"`
	Components *Components            `json:"components,omitempty" yaml:"components,omitempty"`
	Tags       []Tag                  `json:"tags,omitempty" yaml:"tags,omitempty"`
}

type Info struct {
	Title          string   `json:"title" yaml:"title"`
	Description    string   `json:"description,omitempty" yaml:"description,omitempty"`
	TermsOfService string   `json:"termsOfService,omitempty" yaml:"termsOfService,omitempty"`
	Version        string   `json:"version" yaml:"version"`
	Contact        *Contact `json:"contact,omitempty" yaml:"contact,omitempty"`
	License        *License `json:"license,omitempty" yaml:"license,omitempty"`
}

type Contact struct {
	Name  string `json:"name,omitempty" yaml:"name,omitempty"`
	URL   string `json:"url,omitempty" yaml:"url,omitempty"`
	Email string `json:"email,omitempty" yaml:"email,omitempty"`
}

type License struct {
	Name string `json:"name" yaml:"name"`
	URL  string `json:"url,omitempty" yaml:"url,omitempty"`
}

type Server struct {
	URL         string       `json:"url" yaml:"url"`
	Description string       `json:"description,omitempty" yaml:"description,omitempty"`
	Variables   *ServerVars  `json:"variables,omitempty" yaml:"variables,omitempty"`
}

type ServerVars map[string]ServerVar

type ServerVar struct {
	Default     string   `json:"default" yaml:"default"`
	Description string   `json:"description,omitempty" yaml:"description,omitempty"`
	Enum        []string `json:"enum,omitempty" yaml:"enum,omitempty"`
}

type PathItem struct {
	Ref         string       `json:"$ref,omitempty" yaml:"$ref,omitempty"`
	Summary     string       `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string       `json:"description,omitempty" yaml:"description,omitempty"`
	Get         *Operation   `json:"get,omitempty" yaml:"get,omitempty"`
	Post        *Operation   `json:"post,omitempty" yaml:"post,omitempty"`
	Put         *Operation   `json:"put,omitempty" yaml:"put,omitempty"`
	Delete      *Operation   `json:"delete,omitempty" yaml:"delete,omitempty"`
	Patch       *Operation   `json:"patch,omitempty" yaml:"patch,omitempty"`
	Head        *Operation   `json:"head,omitempty" yaml:"head,omitempty"`
	Options     *Operation   `json:"options,omitempty" yaml:"options,omitempty"`
	Trace       *Operation   `json:"trace,omitempty" yaml:"trace,omitempty"`
	Servers     []Server     `json:"servers,omitempty" yaml:"servers,omitempty"`
	Parameters  []Parameter  `json:"parameters,omitempty" yaml:"parameters,omitempty"`
}

type Operation struct {
	Tags         []string              `json:"tags,omitempty" yaml:"tags,omitempty"`
	Summary      string                `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description  string                `json:"description,omitempty" yaml:"description,omitempty"`
	OperationID  string                `json:"operationId,omitempty" yaml:"operationId,omitempty"`
	Parameters   []Parameter           `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	RequestBody  *RequestBody          `json:"requestBody,omitempty" yaml:"requestBody,omitempty"`
	Responses    map[string]Response   `json:"responses" yaml:"responses"`
	Deprecated   bool                  `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
	Security     []SecurityRequirement `json:"security,omitempty" yaml:"security,omitempty"`
	Servers      []Server              `json:"servers,omitempty" yaml:"servers,omitempty"`
}

type Parameter struct {
	Name            string       `json:"name" yaml:"name"`
	In              string       `json:"in" yaml:"in"`
	Description     string       `json:"description,omitempty" yaml:"description,omitempty"`
	Required        bool         `json:"required,omitempty" yaml:"required,omitempty"`
	Deprecated      bool         `json:"deprecated,omitempty" yaml:"deprecated,omitempty"`
	AllowEmptyValue bool         `json:"allowEmptyValue,omitempty" yaml:"allowEmptyValue,omitempty"`
	Schema          *Schema      `json:"schema,omitempty" yaml:"schema,omitempty"`
}

type RequestBody struct {
	Description string               `json:"description,omitempty" yaml:"description,omitempty"`
	Content     map[string]MediaType `json:"content" yaml:"content"`
	Required    bool                 `json:"required,omitempty" yaml:"required,omitempty"`
}

type MediaType struct {
	Schema   *Schema                `json:"schema,omitempty" yaml:"schema,omitempty"`
	Example  interface{}            `json:"example,omitempty" yaml:"example,omitempty"`
	Examples map[string]Example     `json:"examples,omitempty" yaml:"examples,omitempty"`
}

type Example struct {
	Summary       string      `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description   string      `json:"description,omitempty" yaml:"description,omitempty"`
	Value         interface{} `json:"value,omitempty" yaml:"value,omitempty"`
	ExternalValue string      `json:"externalValue,omitempty" yaml:"externalValue,omitempty"`
}

type Response struct {
	Description string               `json:"description" yaml:"description"`
	Headers     map[string]Header    `json:"headers,omitempty" yaml:"headers,omitempty"`
	Content     map[string]MediaType `json:"content,omitempty" yaml:"content,omitempty"`
}

type Header struct {
	Description string  `json:"description,omitempty" yaml:"description,omitempty"`
	Schema      *Schema `json:"schema,omitempty" yaml:"schema,omitempty"`
}

type Schema struct {
	Ref                  string             `json:"$ref,omitempty" yaml:"$ref,omitempty"`
	Type                 string             `json:"type,omitempty" yaml:"type,omitempty"`
	Format               string             `json:"format,omitempty" yaml:"format,omitempty"`
	Description          string             `json:"description,omitempty" yaml:"description,omitempty"`
	Default              interface{}        `json:"default,omitempty" yaml:"default,omitempty"`
	Properties           map[string]*Schema `json:"properties,omitempty" yaml:"properties,omitempty"`
	Items                *Schema            `json:"items,omitempty" yaml:"items,omitempty"`
	AdditionalProperties *Schema            `json:"additionalProperties,omitempty" yaml:"additionalProperties,omitempty"`
	Required             []string           `json:"required,omitempty" yaml:"required,omitempty"`
	Enum                 []string           `json:"enum,omitempty" yaml:"enum,omitempty"`
	Min                  *float64           `json:"minimum,omitempty" yaml:"minimum,omitempty"`
	Max                  *float64           `json:"maximum,omitempty" yaml:"maximum,omitempty"`
	MinLength            *int               `json:"minLength,omitempty" yaml:"minLength,omitempty"`
	MaxLength            *int               `json:"maxLength,omitempty" yaml:"maxLength,omitempty"`
}

type Components struct {
	Schemas         map[string]*Schema       `json:"schemas,omitempty" yaml:"schemas,omitempty"`
	Parameters      map[string]*Parameter    `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	Responses       map[string]*Response     `json:"responses,omitempty" yaml:"responses,omitempty"`
	RequestBodies   map[string]*RequestBody  `json:"requestBodies,omitempty" yaml:"requestBodies,omitempty"`
	SecuritySchemes map[string]SecurityScheme `json:"securitySchemes,omitempty" yaml:"securitySchemes,omitempty"`
}

type SecurityScheme struct {
	Type             string   `json:"type" yaml:"type"`
	Description      string   `json:"description,omitempty" yaml:"description,omitempty"`
	Name             string   `json:"name,omitempty" yaml:"name,omitempty"`
	In               string   `json:"in,omitempty" yaml:"in,omitempty"`
	Scheme           string   `json:"scheme,omitempty" yaml:"scheme,omitempty"`
	BearerFormat     string   `json:"bearerFormat,omitempty" yaml:"bearerFormat,omitempty"`
	Flows            *OAuthFlows `json:"flows,omitempty" yaml:"flows,omitempty"`
}

type OAuthFlows struct {
	Implicit          *OAuthFlow `json:"implicit,omitempty" yaml:"implicit,omitempty"`
	Password          *OAuthFlow `json:"password,omitempty" yaml:"password,omitempty"`
	ClientCredentials *OAuthFlow `json:"clientCredentials,omitempty" yaml:"clientCredentials,omitempty"`
	AuthorizationCode *OAuthFlow `json:"authorizationCode,omitempty" yaml:"authorizationCode,omitempty"`
}

type OAuthFlow struct {
	AuthorizationURL string            `json:"authorizationUrl,omitempty" yaml:"authorizationUrl,omitempty"`
	TokenURL         string            `json:"tokenUrl,omitempty" yaml:"tokenUrl,omitempty"`
	RefreshURL       string            `json:"refreshUrl,omitempty" yaml:"refreshUrl,omitempty"`
	Scopes           map[string]string `json:"scopes" yaml:"scopes"`
}

type SecurityRequirement map[string][]string

type Tag struct {
	Name         string  `json:"name" yaml:"name"`
	Description  string  `json:"description,omitempty" yaml:"description,omitempty"`
}

type Builder struct {
	project *model.Project
}

func NewBuilder(project *model.Project) *Builder {
	return &Builder{project: project}
}

func (b *Builder) Build(result *model.ScanResult) *OpenAPI {
	openapi := &OpenAPI{
		OpenAPI: "3.0.3",
		Info: Info{
			Title:       b.project.Name,
			Description: b.project.Description,
			Version:     b.project.Version,
		},
		Servers: []Server{
			{URL: b.project.BasePath},
		},
		Paths: make(map[string]PathItem),
		Components: &Components{
			Schemas: make(map[string]*Schema),
		},
	}

	tagSet := make(map[string]bool)

	for _, api := range result.APIs {
		if api.SoftDeleted {
			continue
		}

		path := openapi.Paths[api.Path]
		op := b.buildOperation(api, tagSet)

		switch strings.ToLower(api.Method) {
		case "get":
			path.Get = op
		case "post":
			path.Post = op
		case "put":
			path.Put = op
		case "delete":
			path.Delete = op
		case "patch":
			path.Patch = op
		case "head":
			path.Head = op
		case "options":
			path.Options = op
		}

		openapi.Paths[api.Path] = path
	}

	for name, schema := range result.Schemas {
		openapi.Components.Schemas[name] = toOpenAPISchema(schema)
	}

	for tag := range tagSet {
		openapi.Tags = append(openapi.Tags, Tag{Name: tag})
	}

	sort.Slice(openapi.Tags, func(i, j int) bool {
		return openapi.Tags[i].Name < openapi.Tags[j].Name
	})

	return openapi
}

func (b *Builder) buildOperation(api *model.API, tagSet map[string]bool) *Operation {
	op := &Operation{
		Summary:     api.Summary,
		Description: api.Description,
		OperationID: fmt.Sprintf("%s_%s", strings.ToLower(api.Method), strings.ReplaceAll(api.Path, "/", "_")),
		Tags:        api.Tags,
		Responses:   make(map[string]Response),
	}

	for _, tag := range api.Tags {
		tagSet[tag] = true
	}

	bodyParams := make([]model.Param, 0)
	for _, param := range api.Params {
		if param.In == "body" {
			bodyParams = append(bodyParams, param)
		} else {
			op.Parameters = append(op.Parameters, Parameter{
				Name:        param.Name,
				In:          param.In,
				Description: param.Description,
				Required:    param.Required,
				Schema:      paramSchema(&param),
			})
		}
	}

	if len(bodyParams) > 0 {
		bodyParam := bodyParams[0]
		op.RequestBody = &RequestBody{
			Description: bodyParam.Description,
			Required:    bodyParam.Required,
			Content: map[string]MediaType{
				"application/json": {
					Schema: toOpenAPISchema(bodyParam.Schema),
				},
			},
		}
	}

	statusCodes := make([]int, 0)
	for code := range api.Responses {
		statusCodes = append(statusCodes, code)
	}
	sort.Ints(statusCodes)

	for _, code := range statusCodes {
		resp := api.Responses[code]
		openapiResp := Response{
			Description: resp.Description,
		}
		if resp.Schema != nil {
			openapiResp.Content = map[string]MediaType{
				"application/json": {
					Schema: toOpenAPISchema(resp.Schema),
				},
			}
		}
		op.Responses[strconv.Itoa(code)] = openapiResp
	}

	return op
}

func paramSchema(p *model.Param) *Schema {
	if p.Schema != nil {
		return toOpenAPISchema(p.Schema)
	}

	typeMap := map[string]Schema{
		"string":  {Type: "string"},
		"integer": {Type: "integer", Format: "int64"},
		"number":  {Type: "number", Format: "double"},
		"boolean": {Type: "boolean"},
		"bool":    {Type: "boolean"},
		"int":     {Type: "integer", Format: "int32"},
		"int32":   {Type: "integer", Format: "int32"},
		"int64":   {Type: "integer", Format: "int64"},
	}

	if s, ok := typeMap[p.Type]; ok {
		return &s
	}
	return &Schema{Type: "string"}
}

func toOpenAPISchema(s *model.Schema) *Schema {
	if s == nil {
		return nil
	}

	if s.Ref != "" {
		return &Schema{Ref: s.Ref}
	}

	schema := &Schema{
		Type:                 s.Type,
		Format:               s.Format,
		Description:          s.Description,
		Enum:                 s.Enum,
		Min:                  s.Min,
		Max:                  s.Max,
		Required:             s.Required,
		AdditionalProperties: toOpenAPISchema(s.AdditionalProperties),
	}

	if s.Properties != nil {
		schema.Properties = make(map[string]*Schema)
		for k, v := range s.Properties {
			schema.Properties[k] = toOpenAPISchema(v)
		}
	}

	if s.Items != nil {
		schema.Items = toOpenAPISchema(s.Items)
	}

	return schema
}
