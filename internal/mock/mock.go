package mock

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yourteam/apidoc/internal/model"
)

const (
	snowflakeEpoch     int64 = 1609459200000
	snowflakeWorkerID  int64 = 1
	snowflakeMaxSeq    int64 = 4095
	snowflakeWorkerShift       = 12
	snowflakeTimeShift         = 22
)

var (
	chineseNames = []string{
		"张三", "李四", "王五", "赵六", "钱七", "孙八", "周九", "吴十",
		"郑一", "王二", "陈明", "林华", "黄强", "刘洋", "杨帆", "徐峰",
		"马超", "高峰", "夏宇", "曹阳", "邓辉", "曾亮", "彭飞", "吕涛",
		"苏婷", "卢芳", "蒋丽", "蔡红", "贾莹", "丁燕", "魏雪", "薛梅",
	}
	emailDomains = []string{"gmail.com", "qq.com", "163.com", "outlook.com", "yahoo.com"}
	phonePrefix  = []string{"130", "131", "132", "133", "134", "135", "136", "137", "138", "139", "150", "151", "152", "153", "155", "156", "157", "158", "159", "180", "181", "182", "183", "184", "185", "186", "187", "188", "189"}
	englishChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	chineseChars = "的一是不了人我在有他这为之大来以个中上们到说国和地也子时出就分对生可下年要过家发学只成对天能用方民然于而同工月定新法等部经力过水自作多然如事此样理现心学战远还几"
)

type SnowflakeGenerator struct {
	mu       sync.Mutex
	lastTime int64
	seq      int64
	workerID int64
}

func NewSnowflakeGenerator() *SnowflakeGenerator {
	return &SnowflakeGenerator{
		workerID: snowflakeWorkerID,
	}
}

func (s *SnowflakeGenerator) Generate() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli()

	if now == s.lastTime {
		s.seq = (s.seq + 1) & snowflakeMaxSeq
		if s.seq == 0 {
			for now <= s.lastTime {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		s.seq = 0
	}

	s.lastTime = now
	return ((now - snowflakeEpoch) << snowflakeTimeShift) | (s.workerID << snowflakeWorkerShift) | s.seq
}

type Generator struct {
	rand        *rand.Rand
	snowflake   *SnowflakeGenerator
	schemaRefs  map[string]*model.Schema
}

func NewGenerator() *Generator {
	return &Generator{
		rand:      rand.New(rand.NewSource(time.Now().UnixNano())),
		snowflake: NewSnowflakeGenerator(),
		schemaRefs: make(map[string]*model.Schema),
	}
}

func (g *Generator) SetSchemaRefs(refs map[string]*model.Schema) {
	g.schemaRefs = refs
}

func (g *Generator) Generate(schema *model.Schema) interface{} {
	if schema == nil {
		return nil
	}

	if schema.Ref != "" {
		refName := strings.TrimPrefix(schema.Ref, "#/components/schemas/")
		if ref, ok := g.schemaRefs[refName]; ok {
			return g.Generate(ref)
		}
		return nil
	}

	if len(schema.Enum) > 0 {
		return schema.Enum[g.rand.Intn(len(schema.Enum))]
	}

	switch schema.Type {
	case "object":
		return g.generateObject(schema)
	case "array":
		return g.generateArray(schema)
	case "string":
		return g.generateString(schema)
	case "integer", "number":
		return g.generateNumber(schema)
	case "boolean", "bool":
		return g.rand.Intn(2) == 0
	default:
		return g.generateString(schema)
	}
}

func (g *Generator) generateObject(schema *model.Schema) interface{} {
	result := make(map[string]interface{})

	if schema.AdditionalProperties != nil {
		keyCount := g.rand.Intn(3) + 1
		for i := 0; i < keyCount; i++ {
			key := g.randomEnglishString(5)
			result[key] = g.Generate(schema.AdditionalProperties)
		}
		return result
	}

	if schema.Properties == nil {
		return result
	}

	for name, prop := range schema.Properties {
		if g.shouldIncludeField(name, schema.Required) {
			result[name] = g.generateField(name, prop)
		}
	}

	return result
}

func (g *Generator) shouldIncludeField(name string, required []string) bool {
	for _, r := range required {
		if r == name {
			return true
		}
	}
	return g.rand.Intn(3) != 0
}

func (g *Generator) generateField(fieldName string, schema *model.Schema) interface{} {
	lowerName := strings.ToLower(fieldName)

	if g.isIDField(fieldName, schema) {
		return g.snowflake.Generate()
	}

	if g.isNameField(fieldName, lowerName) {
		return chineseNames[g.rand.Intn(len(chineseNames))]
	}

	if g.isEmailField(fieldName, lowerName) {
		return g.generateEmail()
	}

	if g.isPhoneField(fieldName, lowerName) {
		return g.generatePhone()
	}

	return g.Generate(schema)
}

func (g *Generator) isIDField(name string, schema *model.Schema) bool {
	if schema.IsIDField {
		return true
	}
	if !schema.IsInt64 && schema.Type != "integer" && schema.Type != "number" {
		return false
	}
	upperName := strings.ToUpper(name)
	return upperName == "ID" || strings.HasSuffix(upperName, "ID") || strings.HasSuffix(upperName, "_ID")
}

func (g *Generator) isNameField(name, lowerName string) bool {
	return name == "name" || name == "Name" || lowerName == "username" || lowerName == "用户名" || strings.Contains(lowerName, "name")
}

func (g *Generator) isEmailField(name, lowerName string) bool {
	return name == "email" || name == "Email" || lowerName == "邮箱" || strings.Contains(lowerName, "email")
}

func (g *Generator) isPhoneField(name, lowerName string) bool {
	return lowerName == "phone" || lowerName == "mobile" || lowerName == "手机" || lowerName == "电话" ||
		strings.Contains(lowerName, "phone") || strings.Contains(lowerName, "mobile")
}

func (g *Generator) generateArray(schema *model.Schema) []interface{} {
	count := g.rand.Intn(5) + 1
	result := make([]interface{}, count)
	for i := 0; i < count; i++ {
		result[i] = g.Generate(schema.Items)
	}
	return result
}

func (g *Generator) generateString(schema *model.Schema) string {
	switch schema.Format {
	case "date", "date-time", "datetime":
		return g.generateDate(schema)
	case "email":
		return g.generateEmail()
	default:
		if g.rand.Intn(2) == 0 {
			return g.randomEnglishString(8)
		}
		return g.randomChineseString(4)
	}
}

func (g *Generator) generateEmail() string {
	name := g.randomEnglishString(6)
	domain := emailDomains[g.rand.Intn(len(emailDomains))]
	return fmt.Sprintf("%s@%s", name, domain)
}

func (g *Generator) generatePhone() string {
	prefix := phonePrefix[g.rand.Intn(len(phonePrefix))]
	suffix := g.randomDigits(8)
	return prefix + suffix
}

func (g *Generator) generateDate(schema *model.Schema) string {
	days := g.rand.Intn(60) - 30
	now := time.Now().AddDate(0, 0, days)
	if schema.Format == "date" {
		return now.Format("2006-01-02")
	}
	return now.Format(time.RFC3339)
}

func (g *Generator) generateNumber(schema *model.Schema) interface{} {
	minVal := 0.0
	maxVal := 100.0

	if schema.Min != nil {
		minVal = *schema.Min
	}
	if schema.Max != nil {
		maxVal = *schema.Max
	}

	if maxVal < minVal {
		maxVal = minVal + 100
	}

	if schema.IsInt64 {
		val := g.rand.Int63n(int64(maxVal-minVal+1)) + int64(minVal)
		return val
	}

	if schema.Type == "integer" || schema.Format == "int32" || schema.Format == "int64" {
		val := int64(minVal) + g.rand.Int63n(int64(maxVal-minVal+1))
		if schema.Format == "int32" {
			return int32(val)
		}
		return val
	}

	return minVal + g.rand.Float64()*(maxVal-minVal)
}

func (g *Generator) randomEnglishString(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = englishChars[g.rand.Intn(len(englishChars))]
	}
	return string(b)
}

func (g *Generator) randomChineseString(length int) string {
	runes := []rune(chineseChars)
	b := make([]rune, length)
	for i := range b {
		b[i] = runes[g.rand.Intn(len(runes))]
	}
	return string(b)
}

func (g *Generator) randomDigits(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = '0' + byte(g.rand.Intn(10))
	}
	return string(b)
}

type MockServer struct {
	apis       []*model.API
	schemas    map[string]*model.Schema
	generator  *Generator
	server     *http.Server
	mu         sync.Mutex
}

func NewMockServer(apis []*model.API, schemas map[string]*model.Schema) *MockServer {
	gen := NewGenerator()
	gen.SetSchemaRefs(schemas)
	return &MockServer{
		apis:      apis,
		schemas:   schemas,
		generator: gen,
	}
}

func (m *MockServer) Start(port int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	mux := http.NewServeMux()
	mux.HandleFunc("/", m.handleRequest)

	m.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}

func (m *MockServer) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.server == nil {
		return nil
	}

	return m.server.Close()
}

func (m *MockServer) handleRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	api := m.matchAPI(r.Method, r.URL.Path)
	if api == nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "API not found",
			"path":  r.URL.Path,
			"method": r.Method,
		})
		return
	}

	statusCode := http.StatusOK
	var schema *model.Schema

	if len(api.Responses) > 0 {
		for code, resp := range api.Responses {
			if code >= 200 && code < 300 {
				statusCode = code
				schema = resp.Schema
				break
			}
		}
		if schema == nil {
			for code, resp := range api.Responses {
				statusCode = code
				schema = resp.Schema
				break
			}
		}
	}

	w.WriteHeader(statusCode)

	if schema != nil {
		data := m.generator.Generate(schema)
		json.NewEncoder(w).Encode(data)
	} else {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "success",
			"code":    0,
		})
	}
}

func (m *MockServer) matchAPI(method, path string) *model.API {
	method = strings.ToUpper(method)

	for _, api := range m.apis {
		if strings.ToUpper(api.Method) != method {
			continue
		}

		if m.pathMatch(api.Path, path) {
			return api
		}
	}

	return nil
}

func (m *MockServer) pathMatch(pattern, path string) bool {
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")

	if len(patternParts) != len(pathParts) {
		return false
	}

	for i, part := range patternParts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			continue
		}
		if strings.HasPrefix(part, ":") {
			continue
		}
		if part != pathParts[i] {
			return false
		}
	}

	return true
}
