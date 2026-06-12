package renderer

import (
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	"github.com/yourteam/apidoc/internal/diff"
	"github.com/yourteam/apidoc/internal/model"
	"github.com/yourteam/apidoc/internal/openapi"
)

const htmlTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{.Title}}</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui.css">
  <style>
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; }

    .diff-banner {
      padding: 12px 24px;
      color: white;
      font-weight: 500;
      display: flex;
      align-items: center;
      gap: 24px;
      flex-wrap: wrap;
    }
    .diff-banner.added { background: linear-gradient(90deg, #10b981, #059669); }
    .diff-banner.modified { background: linear-gradient(90deg, #f59e0b, #d97706); }
    .diff-banner.deleted { background: linear-gradient(90deg, #ef4444, #dc2626); }
    .diff-banner.mixed { background: linear-gradient(90deg, #6366f1, #4f46e5); }

    .diff-badge {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 4px 12px;
      background: rgba(255,255,255,0.2);
      border-radius: 999px;
      font-size: 14px;
    }

    .stats-card {
      position: fixed;
      top: 60px;
      right: 20px;
      z-index: 1000;
      background: white;
      border-radius: 12px;
      box-shadow: 0 10px 40px rgba(0,0,0,0.15);
      padding: 16px;
      min-width: 220px;
      font-size: 13px;
    }
    .stats-card h3 {
      font-size: 14px;
      margin-bottom: 12px;
      color: #1f2937;
      border-bottom: 1px solid #e5e7eb;
      padding-bottom: 8px;
    }
    .stats-row {
      display: flex;
      justify-content: space-between;
      padding: 4px 0;
      color: #4b5563;
    }
    .stats-value { font-weight: 600; color: #111827; }
    .coverage-high { color: #10b981; }
    .coverage-medium { color: #f59e0b; }
    .coverage-low { color: #ef4444; }

    .mock-btn {
      position: fixed;
      top: 60px;
      left: 20px;
      z-index: 1000;
      background: linear-gradient(135deg, #6366f1, #8b5cf6);
      color: white;
      border: none;
      padding: 12px 20px;
      border-radius: 8px;
      font-weight: 600;
      cursor: pointer;
      box-shadow: 0 4px 12px rgba(99, 102, 241, 0.4);
      transition: all 0.2s;
    }
    .mock-btn:hover {
      transform: translateY(-2px);
      box-shadow: 0 6px 20px rgba(99, 102, 241, 0.5);
    }
    .mock-btn.active {
      background: linear-gradient(135deg, #10b981, #059669);
    }
    .mock-btn:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }

    .swagger-ui .topbar { display: none; }
    #swagger-ui { padding-top: 10px; }
  </style>
</head>
<body>
  {{if .DiffBanner}}
  <div class="diff-banner {{.DiffBannerClass}}">
    <span>📢 API 文档已更新</span>
    {{if .DiffCount.Added}}<span class="diff-badge">✨ 新增 {{.DiffCount.Added}} 个接口</span>{{end}}
    {{if .DiffCount.Modified}}<span class="diff-badge">📝 修改 {{.DiffCount.Modified}} 个接口</span>{{end}}
    {{if .DiffCount.Deleted}}<span class="diff-badge">🗑️ 删除 {{.DiffCount.Deleted}} 个接口</span>{{end}}
  </div>
  {{end}}

  {{if .Stats}}
  <div class="stats-card">
    <h3>📊 文档统计</h3>
    <div class="stats-row">
      <span>接口总数</span>
      <span class="stats-value">{{.Stats.TotalAPIs}}</span>
    </div>
    <div class="stats-row">
      <span>文档覆盖率</span>
      <span class="stats-value {{.CoverageClass}}">{{printf "%.1f%%" (multiply .Stats.CoverageRate 100)}}</span>
    </div>
    {{if .Stats.Warnings}}
    <div class="stats-row" style="color: #ef4444;">
      <span>告警数</span>
      <span class="stats-value">{{len .Stats.Warnings}}</span>
    </div>
    {{end}}
  </div>
  {{end}}

  <button id="mockBtn" class="mock-btn" onclick="toggleMock()">🚀 启动 Mock Server</button>

  <div id="swagger-ui"></div>

  <script src="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui-bundle.js"></script>
  <script src="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui-standalone-preset.js"></script>
  <script>
    const spec = {{.SpecJSON}};
    let mockServerRunning = false;
    let mockPort = {{.MockPort}};

    window.ui = SwaggerUIBundle({
      spec: spec,
      dom_id: '#swagger-ui',
      deepLinking: true,
      presets: [
        SwaggerUIBundle.presets.apis,
        SwaggerUIStandalonePreset
      ],
      layout: "StandaloneLayout",
      docExpansion: "list",
      defaultModelsExpandDepth: 1,
      defaultModelExpandDepth: 1,
      showCommonExtensions: true,
      showRequestHeaders: true,
      tryItOutEnabled: false
    });

    async function toggleMock() {
      const btn = document.getElementById('mockBtn');
      if (mockServerRunning) {
        btn.disabled = true;
        btn.textContent = '⏳ 关闭中...';
        try {
          await fetch('/api/mock/stop', { method: 'POST' });
          mockServerRunning = false;
          btn.textContent = '🚀 启动 Mock Server';
          btn.classList.remove('active');
          updateSwaggerServer('{{.OriginalServer}}');
        } catch (e) {
          console.error('Stop mock server failed:', e);
        }
        btn.disabled = false;
      } else {
        btn.disabled = true;
        btn.textContent = '⏳ 启动中...';
        try {
          const res = await fetch('/api/mock/start', { method: 'POST' });
          const data = await res.json();
          if (data.port) {
            mockPort = data.port;
          }
          mockServerRunning = true;
          btn.textContent = '✅ Mock Server 运行中 (端口 ' + mockPort + ')';
          btn.classList.add('active');
          updateSwaggerServer('http://localhost:' + mockPort);
        } catch (e) {
          console.error('Start mock server failed:', e);
          btn.textContent = '❌ 启动失败';
          setTimeout(() => {
            btn.textContent = '🚀 启动 Mock Server';
          }, 2000);
        }
        btn.disabled = false;
      }
    }

    function updateSwaggerServer(url) {
      spec.servers = [{ url: url }];
      window.ui.updateSpec(spec);
    }

    window.addEventListener('beforeunload', async () => {
      if (mockServerRunning) {
        await fetch('/api/mock/stop', { method: 'POST' });
      }
    });
  </script>
</body>
</html>`

type DiffCount struct {
	Added    int
	Modified int
	Deleted  int
}

type HTMLData struct {
	Title            string
	SpecJSON         template.JS
	DiffBanner       bool
	DiffBannerClass  string
	DiffCount        DiffCount
	Stats            *model.Stats
	CoverageClass    string
	OriginalServer   string
	MockPort         int
}

var funcMap = template.FuncMap{
	"multiply": func(a float64, b int) float64 {
		return a * float64(b)
	},
}

func ToHTML(doc *openapi.OpenAPI, result *diff.DiffResult, stats *model.Stats, mockPort int) (string, error) {
	specBytes, err := json.Marshal(doc)
	if err != nil {
		return "", fmt.Errorf("marshal openapi spec: %w", err)
	}

	data := HTMLData{
		Title:    doc.Info.Title,
		SpecJSON: template.JS(specBytes),
		Stats:    stats,
		MockPort: mockPort,
	}

	if len(doc.Servers) > 0 {
		data.OriginalServer = doc.Servers[0].URL
	} else {
		data.OriginalServer = "/"
	}

	if stats != nil {
		if stats.CoverageRate >= 0.8 {
			data.CoverageClass = "coverage-high"
		} else if stats.CoverageRate >= 0.5 {
			data.CoverageClass = "coverage-medium"
		} else {
			data.CoverageClass = "coverage-low"
		}
	}

	if result != nil {
		diffCount := DiffCount{
			Added:    len(result.Added),
			Modified: len(result.Modified),
			Deleted:  len(result.Deleted),
		}
		data.DiffCount = diffCount
		data.DiffBanner = diffCount.Added > 0 || diffCount.Modified > 0 || diffCount.Deleted > 0

		if data.DiffBanner {
			switch {
			case diffCount.Added > 0 && diffCount.Modified == 0 && diffCount.Deleted == 0:
				data.DiffBannerClass = "added"
			case diffCount.Modified > 0 && diffCount.Added == 0 && diffCount.Deleted == 0:
				data.DiffBannerClass = "modified"
			case diffCount.Deleted > 0 && diffCount.Added == 0 && diffCount.Modified == 0:
				data.DiffBannerClass = "deleted"
			default:
				data.DiffBannerClass = "mixed"
			}
		}
	}

	tmpl, err := template.New("swagger").Funcs(funcMap).Parse(htmlTemplate)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}

	var sb strings.Builder
	if err := tmpl.Execute(&sb, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}

	return sb.String(), nil
}
