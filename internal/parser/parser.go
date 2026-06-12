package parser

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yourteam/apidoc/internal/model"
	schemapkg "github.com/yourteam/apidoc/internal/schema"
)

type Parser struct {
	fset         *token.FileSet
	schemaParser *schemapkg.Parser
	handlers     map[string]*handlerInfo
	types        map[string]ast.Expr
	enums        map[string][]string
}

type handlerInfo struct {
	name    string
	comment *ast.CommentGroup
	decl    *ast.FuncDecl
	file    string
	line    int
}

type routeInfo struct {
	method      string
	path        string
	handlerName string
}

var httpMethods = map[string]bool{
	"GET":     true,
	"POST":    true,
	"PUT":     true,
	"DELETE":  true,
	"PATCH":   true,
	"HEAD":    true,
	"OPTIONS": true,
}

func New() *Parser {
	return &Parser{
		fset:         token.NewFileSet(),
		schemaParser: schemapkg.NewParser(),
		handlers:     make(map[string]*handlerInfo),
		types:        make(map[string]ast.Expr),
		enums:        make(map[string][]string),
	}
}

func (p *Parser) Scan(dir string) (*model.ScanResult, error) {
	p.handlers = make(map[string]*handlerInfo)
	p.types = make(map[string]ast.Expr)
	p.enums = make(map[string][]string)
	p.schemaParser = schemapkg.NewParser()

	files, err := collectGoFiles(dir)
	if err != nil {
		return nil, fmt.Errorf("collect go files: %w", err)
	}

	for _, file := range files {
		if err := p.parseFile(file); err != nil {
			return nil, fmt.Errorf("parse file %s: %w", file, err)
		}
	}

	for name, values := range p.enums {
		p.schemaParser.RegisterEnum(name, values)
	}

	routes := p.extractRoutes(files)

	apis := make([]*model.API, 0)
	for _, route := range routes {
		api := p.buildAPI(route)
		if api != nil {
			apis = append(apis, api)
		}
	}

	for typeName, typeExpr := range p.types {
		p.schemaParser.ParseType(typeExpr, typeName)
	}

	return &model.ScanResult{
		APIs:     apis,
		Schemas:  p.schemaParser.GetAllSchemas(),
		ScanTime: time.Now(),
	}, nil
}

func collectGoFiles(dir string) ([]string, error) {
	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func (p *Parser) parseFile(filename string) error {
	src, err := os.ReadFile(filename)
	if err != nil {
		return err
	}

	file, err := parser.ParseFile(p.fset, filename, src, parser.ParseComments)
	if err != nil {
		return err
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			p.parseFuncDecl(node, filename)
		case *ast.GenDecl:
			p.parseGenDecl(node)
		}
		return true
	})

	return nil
}

func (p *Parser) parseFuncDecl(decl *ast.FuncDecl, filename string) {
	if decl.Name == nil {
		return
	}

	handlerName := decl.Name.Name
	p.handlers[handlerName] = &handlerInfo{
		name:    handlerName,
		comment: decl.Doc,
		decl:    decl,
		file:    filename,
		line:    p.fset.Position(decl.Pos()).Line,
	}
}

func (p *Parser) parseGenDecl(decl *ast.GenDecl) {
	if decl.Tok == token.CONST {
		p.parseEnum(decl)
	} else if decl.Tok == token.TYPE {
		for _, spec := range decl.Specs {
			if typeSpec, ok := spec.(*ast.TypeSpec); ok {
				p.types[typeSpec.Name.Name] = typeSpec.Type
			}
		}
	}
}

func (p *Parser) parseEnum(decl *ast.GenDecl) {
	var enumType string
	values := make([]string, 0)

	for _, spec := range decl.Specs {
		if vs, ok := spec.(*ast.ValueSpec); ok {
			if vs.Type != nil {
				if ident, ok := vs.Type.(*ast.Ident); ok {
					enumType = ident.Name
				}
			}
			for _, val := range vs.Values {
				if bl, ok := val.(*ast.BasicLit); ok {
					v := strings.Trim(bl.Value, "\"")
					values = append(values, v)
				}
			}
		}
	}

	if enumType != "" && len(values) > 0 {
		p.enums[enumType] = values
	}
}

func (p *Parser) extractRoutes(files []string) []routeInfo {
	routes := make([]routeInfo, 0)

	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		f, err := parser.ParseFile(p.fset, file, src, parser.ParseComments)
		if err != nil {
			continue
		}

		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if route := p.parseRouteCall(call); route != nil {
					routes = append(routes, *route)
				}
			}
			return true
		})
	}

	return routes
}

func (p *Parser) parseRouteCall(call *ast.CallExpr) *routeInfo {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}

	methodName := strings.ToUpper(sel.Sel.Name)
	if !httpMethods[methodName] {
		return nil
	}

	if len(call.Args) < 2 {
		return nil
	}

	pathLit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || pathLit.Kind != token.STRING {
		return nil
	}
	path := strings.Trim(pathLit.Value, "\"")

	handlerName := ""
	switch arg := call.Args[1].(type) {
	case *ast.Ident:
		handlerName = arg.Name
	case *ast.SelectorExpr:
		handlerName = arg.Sel.Name
	}

	if handlerName == "" {
		return nil
	}

	return &routeInfo{
		method:      methodName,
		path:        path,
		handlerName: handlerName,
	}
}

func (p *Parser) buildAPI(route routeInfo) *model.API {
	handler, ok := p.handlers[route.handlerName]
	if !ok {
		return &model.API{
			ID:          fmt.Sprintf("%s_%s", route.method, route.path),
			Path:        route.path,
			Method:      route.method,
			HandlerName: route.handlerName,
			LastScanned: time.Now(),
		}
	}

	api := &model.API{
		ID:          fmt.Sprintf("%s_%s", route.method, route.path),
		Path:        route.path,
		Method:      route.method,
		HandlerName: route.handlerName,
		HandlerFile: handler.file,
		HandlerLine: handler.line,
		Responses:   make(map[int]model.Response),
		LastScanned: time.Now(),
	}

	if handler.comment != nil {
		annotations := p.parseAnnotations(handler.comment)
		api.Summary = annotations.summary
		api.Description = annotations.description
		api.Tags = annotations.tags
		api.Params = annotations.params
		api.Responses = annotations.responses

		if annotations.routerPath != "" {
			api.Path = annotations.routerPath
		}
		if annotations.routerMethod != "" {
			api.Method = annotations.routerMethod
			api.ID = fmt.Sprintf("%s_%s", api.Method, api.Path)
		}
	}

	return api
}

type annotations struct {
	summary      string
	description  string
	tags         []string
	params       []model.Param
	responses    map[int]model.Response
	routerPath   string
	routerMethod string
}

func (p *Parser) parseAnnotations(comment *ast.CommentGroup) annotations {
	ann := annotations{
		responses: make(map[int]model.Response),
	}

	lines := extractLines(comment)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "@Summary") {
			ann.summary = strings.TrimSpace(strings.TrimPrefix(line, "@Summary"))
		} else if strings.HasPrefix(line, "@Description") {
			ann.description = strings.TrimSpace(strings.TrimPrefix(line, "@Description"))
		} else if strings.HasPrefix(line, "@Tags") {
			tagsStr := strings.TrimSpace(strings.TrimPrefix(line, "@Tags"))
			for _, t := range strings.Split(tagsStr, ",") {
				t = strings.TrimSpace(t)
				if t != "" {
					ann.tags = append(ann.tags, t)
				}
			}
		} else if strings.HasPrefix(line, "@Param") {
			if param := p.parseParam(line); param != nil {
				ann.params = append(ann.params, *param)
			}
		} else if strings.HasPrefix(line, "@Success") {
			if code, resp := p.parseResponse(line, true); code > 0 {
				ann.responses[code] = resp
			}
		} else if strings.HasPrefix(line, "@Failure") {
			if code, resp := p.parseResponse(line, false); code > 0 {
				ann.responses[code] = resp
			}
		} else if strings.HasPrefix(line, "@Router") {
			ann.routerPath, ann.routerMethod = p.parseRouter(line)
		}
	}

	return ann
}

func extractLines(comment *ast.CommentGroup) []string {
	lines := make([]string, 0)
	for _, c := range comment.List {
		text := strings.TrimSpace(c.Text)
		if strings.HasPrefix(text, "/*") {
			text = strings.TrimPrefix(text, "/*")
			text = strings.TrimSuffix(text, "*/")
			for _, line := range strings.Split(text, "\n") {
				line = strings.TrimSpace(line)
				line = strings.TrimPrefix(line, "*")
				line = strings.TrimSpace(line)
				if line != "" {
					lines = append(lines, line)
				}
			}
		} else {
			text = strings.TrimPrefix(text, "//")
			text = strings.TrimSpace(text)
			if text != "" {
				lines = append(lines, text)
			}
		}
	}
	return lines
}

var paramRegex = regexp.MustCompile(`@Param\s+(\w+)\s+(path|query|body|header|formData)\s+(\w+)\s+(required|optional)\s+(.+)`)

func (p *Parser) parseParam(line string) *model.Param {
	matches := paramRegex.FindStringSubmatch(line)
	if len(matches) < 6 {
		parts := strings.Fields(strings.TrimPrefix(line, "@Param"))
		if len(parts) >= 3 {
			param := &model.Param{
				Name:     parts[0],
				In:       parts[1],
				Type:     "string",
				Required: true,
			}
			if len(parts) > 3 {
				param.Description = strings.Join(parts[3:], " ")
			}
			if len(parts) > 2 {
				param.Type = parts[2]
			}
			return param
		}
		return nil
	}

	param := &model.Param{
		Name:        matches[1],
		In:          matches[2],
		Type:        matches[3],
		Required:    matches[4] == "required",
		Description: matches[5],
	}

	if param.In == "body" {
		typeName := matches[3]
		if typeExpr, ok := p.types[typeName]; ok {
			param.Schema = p.schemaParser.ParseType(typeExpr, typeName)
		} else {
			param.Schema = &model.Schema{
				Ref: fmt.Sprintf("#/components/schemas/%s", typeName),
			}
		}
	}

	return param
}

var responseRegex = regexp.MustCompile(`@(Success|Failure)\s+(\d+)\s+\{(\w+)\}\s+(.+)`)

func (p *Parser) parseResponse(line string, isSuccess bool) (int, model.Response) {
	matches := responseRegex.FindStringSubmatch(line)
	if len(matches) < 5 {
		prefix := "@Failure"
		if isSuccess {
			prefix = "@Success"
		}
		parts := strings.Fields(strings.TrimPrefix(line, prefix))
		if len(parts) >= 2 {
			if code, err := strconv.Atoi(parts[0]); err == nil {
				desc := strings.Join(parts[1:], " ")
				return code, model.Response{Description: desc}
			}
		}
		return 0, model.Response{}
	}

	code, _ := strconv.Atoi(matches[2])
	typeName := matches[3]
	desc := matches[4]

	resp := model.Response{
		Description: desc,
	}

	if typeExpr, ok := p.types[typeName]; ok {
		resp.Schema = p.schemaParser.ParseType(typeExpr, typeName)
	} else if typeName != "" && typeName != "string" && typeName != "object" && typeName != "array" {
		resp.Schema = &model.Schema{
			Ref: fmt.Sprintf("#/components/schemas/%s", typeName),
		}
	}

	return code, resp
}

func (p *Parser) parseRouter(line string) (string, string) {
	parts := strings.Fields(strings.TrimPrefix(line, "@Router"))
	if len(parts) < 2 {
		return "", ""
	}

	path := parts[0]
	method := strings.ToUpper(strings.Trim(parts[1], "[]"))

	return path, method
}
