package parser

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	p := New()
	assert.NotNil(t, p)
}

func TestScan(t *testing.T) {
	tmpDir := t.TempDir()

	testCode := `package testapi

import "time"

type User struct {
	ID   int64  ` + "`" + `json:"id" binding:"required"` + "`" + `
	Name string ` + "`" + `json:"name" binding:"required"` + "`" + `
}

type CreateUserRequest struct {
	Name string ` + "`" + `json:"name" binding:"required"` + "`" + `
}

// @Summary 创建用户
// @Description 创建新用户
// @Tags 用户
// @Param user body CreateUserRequest true "用户信息"
// @Success 200 {object} User "成功"
// @Router /users [post]
func CreateUser(c interface{}) {}

// @Summary 获取用户列表
// @Tags 用户
// @Param page query int false "页码"
// @Success 200 {object} User "成功"
// @Router /users [get]
func ListUsers(c interface{}) {}

func SetupRouter(r interface{}) {
	r.POST("/users", CreateUser)
	r.GET("/users", ListUsers)
}
`

	err := os.WriteFile(filepath.Join(tmpDir, "api.go"), []byte(testCode), 0644)
	require.NoError(t, err)

	p := New()
	result, err := p.Scan(tmpDir)
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Len(t, result.APIs, 2)
	assert.NotEmpty(t, result.Schemas)

	apiMap := make(map[string]bool)
	for _, api := range result.APIs {
		apiMap[api.Method+" "+api.Path] = true
	}

	assert.True(t, apiMap["POST /users"])
	assert.True(t, apiMap["GET /users"])

	_, hasUser := result.Schemas["User"]
	assert.True(t, hasUser, "User schema should be parsed")

	_, hasCreateReq := result.Schemas["CreateUserRequest"]
	assert.True(t, hasCreateReq, "CreateUserRequest schema should be parsed")
}

func TestCollectGoFiles(t *testing.T) {
	tmpDir := t.TempDir()

	err := os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte("package main"), 0644)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(tmpDir, "api.go"), []byte("package main"), 0644)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(tmpDir, "api_test.go"), []byte("package main"), 0644)
	require.NoError(t, err)

	subDir := filepath.Join(tmpDir, "sub")
	err = os.Mkdir(subDir, 0755)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(subDir, "sub.go"), []byte("package sub"), 0644)
	require.NoError(t, err)

	files, err := collectGoFiles(tmpDir)
	require.NoError(t, err)
	assert.Len(t, files, 3)
}
