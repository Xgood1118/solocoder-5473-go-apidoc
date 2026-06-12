package schema

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"strings"

	"github.com/yourteam/apidoc/internal/model"
)

type Parser struct {
	typeCache  map[string]*model.Schema
	processing map[string]bool
	enums      map[string]*model.EnumDef
	typeInfo   *types.Info
}

func NewParser() *Parser {
	return &Parser{
		typeCache:  make(map[string]*model.Schema),
		processing: make(map[string]bool),
		enums:      make(map[string]*model.EnumDef),
	}
}

func (p *Parser) SetTypeInfo(info *types.Info) {
	p.typeInfo = info
}

func (p *Parser) RegisterEnum(typeName string, values []string) {
	p.enums[typeName] = &model.EnumDef{
		Type:   typeName,
		Values: values,
	}
}

func (p *Parser) ParseType(expr ast.Expr, typeName string) *model.Schema {
	fullName := typeName
	if fullName == "" {
		fullName = p.getTypeName(expr)
	}

	if enum, ok := p.enums[fullName]; ok {
		return &model.Schema{
			Type: "string",
			Enum: enum.Values,
		}
	}

	if p.processing[fullName] {
		return &model.Schema{
			Ref: fmt.Sprintf("#/components/schemas/%s", fullName),
		}
	}

	if cached, ok := p.typeCache[fullName]; ok {
		return cached
	}

	p.processing[fullName] = true
	defer delete(p.processing, fullName)

	schema := p.parseExpr(expr, fullName)
	if fullName != "" && schema != nil && schema.Ref == "" {
		schema.Name = fullName
		p.typeCache[fullName] = schema
	}

	return schema
}

func (p *Parser) parseExpr(expr ast.Expr, typeName string) *model.Schema {
	switch e := expr.(type) {
	case *ast.Ident:
		return p.parseIdent(e, typeName)
	case *ast.StarExpr:
		return p.ParseType(e.X, typeName)
	case *ast.ArrayType:
		return p.parseArray(e, typeName)
	case *ast.MapType:
		return p.parseMap(e, typeName)
	case *ast.StructType:
		return p.parseStruct(e, typeName)
	case *ast.SelectorExpr:
		return p.parseSelector(e, typeName)
	case *ast.InterfaceType:
		return &model.Schema{Type: "object"}
	default:
		return &model.Schema{Type: "object"}
	}
}

func (p *Parser) parseIdent(ident *ast.Ident, typeName string) *model.Schema {
	basicType := map[string]model.Schema{
		"string":  {Type: "string"},
		"bool":    {Type: "boolean"},
		"int":     {Type: "integer", Format: "int32"},
		"int8":    {Type: "integer", Format: "int8"},
		"int16":   {Type: "integer", Format: "int16"},
		"int32":   {Type: "integer", Format: "int32"},
		"int64":   {Type: "integer", Format: "int64", IsInt64: true},
		"uint":    {Type: "integer", Format: "int32"},
		"uint8":   {Type: "integer", Format: "int8"},
		"uint16":  {Type: "integer", Format: "int16"},
		"uint32":  {Type: "integer", Format: "int32"},
		"uint64":  {Type: "integer", Format: "int64", IsInt64: true},
		"float32": {Type: "number", Format: "float"},
		"float64": {Type: "number", Format: "double"},
		"byte":    {Type: "string", Format: "byte"},
		"rune":    {Type: "string"},
		"time.Time": {Type: "string", Format: "date-time"},
	}

	name := ident.Name
	if fullSchema, ok := basicType[name]; ok {
		s := fullSchema
		return &s
	}

	if p.typeInfo != nil {
		if obj := p.typeInfo.ObjectOf(ident); obj != nil {
			if typeName == "" {
				typeName = obj.Name()
			}
			if typeSpec, ok := obj.Type().(*types.Named); ok {
				underlying := typeSpec.Underlying()
				switch u := underlying.(type) {
				case *types.Basic:
					basicName := u.Name()
					if s, ok := basicType[basicName]; ok {
						sch := s
						return &sch
					}
				}
			}
		}
	}

	return &model.Schema{
		Ref: fmt.Sprintf("#/components/schemas/%s", typeName),
	}
}

func (p *Parser) parseArray(arr *ast.ArrayType, typeName string) *model.Schema {
	itemSchema := p.ParseType(arr.Elt, typeName+"Item")
	return &model.Schema{
		Type:  "array",
		Items: itemSchema,
	}
}

func (p *Parser) parseMap(m *ast.MapType, typeName string) *model.Schema {
	valueSchema := p.ParseType(m.Value, typeName+"Value")
	return &model.Schema{
		Type:                 "object",
		AdditionalProperties: valueSchema,
	}
}

func (p *Parser) parseStruct(str *ast.StructType, typeName string) *model.Schema {
	schema := &model.Schema{
		Type:       "object",
		Properties: make(map[string]*model.Schema),
		Required:   make([]string, 0),
	}

	if str.Fields == nil {
		return schema
	}

	for _, field := range str.Fields.List {
		fieldSchemas := p.parseStructField(field, typeName)
		for _, fs := range fieldSchemas {
			schema.Properties[fs.Name] = fs.Schema
			if fs.Required {
				schema.Required = append(schema.Required, fs.Name)
			}
		}
	}

	return schema
}

type fieldSchema struct {
	Name     string
	Schema   *model.Schema
	Required bool
}

func (p *Parser) parseStructField(field *ast.Field, parentName string) []fieldSchema {
	result := make([]fieldSchema, 0)

	tagInfo := parseTag(field.Tag)

	if tagInfo.name == "-" {
		return result
	}

	if len(field.Names) == 0 {
		fieldType := p.ParseType(field.Type, parentName+"_embedded")
		if fieldType.Ref != "" {
			if embedded, ok := p.typeCache[strings.TrimPrefix(fieldType.Ref, "#/components/schemas/")]; ok {
				for k, v := range embedded.Properties {
					result = append(result, fieldSchema{
						Name:     k,
						Schema:   v,
						Required: contains(embedded.Required, k),
					})
				}
			}
		}
		return result
	}

	fieldType := p.ParseType(field.Type, parentName+"_"+field.Names[0].Name)
	fieldType.Description = tagInfo.description
	fieldType.IsIDField = tagInfo.isID

	if tagInfo.min != nil {
		fieldType.Min = tagInfo.min
	}
	if tagInfo.max != nil {
		fieldType.Max = tagInfo.max
	}

	name := tagInfo.name
	if name == "" && len(field.Names) > 0 {
		name = field.Names[0].Name
	}

	for _, fieldName := range field.Names {
		n := name
		if n == "" {
			n = fieldName.Name
		}
		result = append(result, fieldSchema{
			Name:     n,
			Schema:   fieldType,
			Required: tagInfo.required,
		})
	}

	return result
}

type tagInfo struct {
	name        string
	required    bool
	description string
	isID        bool
	min         *float64
	max         *float64
}

func parseTag(tag *ast.BasicLit) tagInfo {
	info := tagInfo{
		required: true,
	}

	if tag == nil {
		return info
	}

	tagStr := strings.Trim(tag.Value, "`")
	rt := reflect.StructTag(tagStr)

	if jsonTag := rt.Get("json"); jsonTag != "" {
		parts := strings.Split(jsonTag, ",")
		info.name = parts[0]
		for _, p := range parts[1:] {
			if p == "omitempty" {
				info.required = false
			}
		}
	}

	if formTag := rt.Get("form"); formTag != "" && info.name == "" {
		parts := strings.Split(formTag, ",")
		info.name = parts[0]
	}

	if bindingTag := rt.Get("binding"); bindingTag != "" {
		parts := strings.Split(bindingTag, ",")
		for _, p := range parts {
			if p == "required" {
				info.required = true
			}
			if p == "omitempty" || p == "-" {
				info.required = false
			}
			if strings.HasPrefix(p, "min=") {
				if val, err := parseFloat(strings.TrimPrefix(p, "min=")); err == nil {
					info.min = &val
				}
			}
			if strings.HasPrefix(p, "max=") {
				if val, err := parseFloat(strings.TrimPrefix(p, "max=")); err == nil {
					info.max = &val
				}
			}
		}
	}

	if info.name != "" && (strings.Contains(strings.ToLower(info.name), "id") || info.name == "ID") {
		info.isID = true
	}

	return info
}

func (p *Parser) parseSelector(sel *ast.SelectorExpr, typeName string) *model.Schema {
	pkgPath := ""
	if ident, ok := sel.X.(*ast.Ident); ok {
		pkgPath = ident.Name
	}
	fullName := fmt.Sprintf("%s.%s", pkgPath, sel.Sel.Name)

	if fullName == "time.Time" {
		return &model.Schema{Type: "string", Format: "date-time"}
	}

	return &model.Schema{
		Ref: fmt.Sprintf("#/components/schemas/%s", fullName),
	}
}

func (p *Parser) getTypeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return p.getTypeName(e.X)
	case *ast.SelectorExpr:
		return fmt.Sprintf("%s.%s", p.getTypeName(e.X), e.Sel.Name)
	default:
		return ""
	}
}

func (p *Parser) GetAllSchemas() map[string]*model.Schema {
	return p.typeCache
}

func parseFloat(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
