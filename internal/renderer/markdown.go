package renderer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/yourteam/apidoc/internal/model"
	"github.com/yourteam/apidoc/internal/openapi"
)

func ToMarkdown(doc *openapi.OpenAPI, stats *model.Stats) string {
	var sb strings.Builder

	sb.WriteString("# ").Append(doc.Info.Title).Append("\n\n")

	if doc.Info.Description != "" {
		sb.WriteString(doc.Info.Description).Append("\n\n")
	}

	sb.WriteString("**Version**: ").Append(doc.Info.Version).Append("\n\n")

	if stats != nil {
		sb.WriteString("## 统计信息\n\n")
		sb.WriteString(fmt.Sprintf("- **接口总数**: %d\n", stats.TotalAPIs))
		sb.WriteString(fmt.Sprintf("- **文档覆盖率**: %.1f%%\n", stats.CoverageRate*100))
		if len(stats.Warnings) > 0 {
			sb.WriteString("\n### 告警\n\n")
			for _, w := range stats.Warnings {
				sb.WriteString("- ").Append(w).Append("\n")
			}
		}
		sb.WriteString("\n")
	}

	if len(doc.Servers) > 0 {
		sb.WriteString("## 服务器\n\n")
		for _, s := range doc.Servers {
			sb.WriteString("- `").Append(s.URL).Append("`")
			if s.Description != "" {
				sb.WriteString(" - ").Append(s.Description)
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## API 接口\n\n")

	paths := make([]string, 0, len(doc.Paths))
	for p := range doc.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	for _, path := range paths {
		pathItem := doc.Paths[path]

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

			sb.WriteString("### `").Append(m.method).Append(" ").Append(path).Append("`\n\n")

			if m.op.Summary != "" {
				sb.WriteString("**").Append(m.op.Summary).Append("**\n\n")
			}

			if m.op.Description != "" {
				sb.WriteString(m.op.Description).Append("\n\n")
			}

			if len(m.op.Tags) > 0 {
				sb.WriteString("**标签**: ")
				for i, tag := range m.op.Tags {
					if i > 0 {
						sb.WriteString(", ")
					}
					sb.WriteString("`").Append(tag).Append("`")
				}
				sb.WriteString("\n\n")
			}

			if len(m.op.Parameters) > 0 {
				sb.WriteString("#### 参数\n\n")
				sb.WriteString("| 名称 | 位置 | 类型 | 必填 | 描述 |\n")
				sb.WriteString("|------|------|------|------|------|\n")
				for _, p := range m.op.Parameters {
					pType := getParamType(p)
					required := "否"
					if p.Required {
						required = "是"
					}
					sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n",
						p.Name, p.In, pType, required, strings.ReplaceAll(p.Description, "\n", " ")))
				}
				sb.WriteString("\n")
			}

			if m.op.RequestBody != nil {
				sb.WriteString("#### 请求体\n\n")
				if m.op.RequestBody.Description != "" {
					sb.WriteString(m.op.RequestBody.Description).Append("\n\n")
				}
				sb.WriteString("```json\n").Append(generateSchemaExampleJSON(m.op.RequestBody)).Append("\n```\n\n")
			}

			if len(m.op.Responses) > 0 {
				sb.WriteString("#### 响应\n\n")
				codes := make([]string, 0, len(m.op.Responses))
				for c := range m.op.Responses {
					codes = append(codes, c)
				}
				sort.Strings(codes)

				for _, code := range codes {
					resp := m.op.Responses[code]
					sb.WriteString("**").Append(code).Append("**: ").Append(resp.Description).Append("\n\n")
					if resp.Content != nil {
						if mt, ok := resp.Content["application/json"]; ok && mt.Schema != nil {
							sb.WriteString("```json\n").Append(generateSchemaExampleJSONFromSchema(mt.Schema)).Append("\n```\n\n")
						}
					}
				}
			}

			sb.WriteString("---\n\n")
		}
	}

	return sb.String()
}

func getParamType(p openapi.Parameter) string {
	if p.Schema != nil {
		if p.Schema.Ref != "" {
			return strings.TrimPrefix(p.Schema.Ref, "#/components/schemas/")
		}
		t := p.Schema.Type
		if p.Schema.Format != "" {
			t += " (" + p.Schema.Format + ")"
		}
		return t
	}
	return "string"
}

func generateSchemaExampleJSON(body *openapi.RequestBody) string {
	if body == nil || body.Content == nil {
		return "{}"
	}
	if mt, ok := body.Content["application/json"]; ok && mt.Schema != nil {
		return generateExampleJSON(mt.Schema)
	}
	return "{}"
}

func generateSchemaExampleJSONFromSchema(s *openapi.Schema) string {
	return generateExampleJSON(s)
}
