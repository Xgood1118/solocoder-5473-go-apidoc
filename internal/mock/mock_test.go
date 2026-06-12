package mock

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yourteam/apidoc/internal/model"
)

func TestSnowflakeGenerator(t *testing.T) {
	gen := NewSnowflakeGenerator()

	id1 := gen.Generate()
	id2 := gen.Generate()
	id3 := gen.Generate()

	assert.True(t, id1 > 0)
	assert.True(t, id2 > id1)
	assert.True(t, id3 > id2)
}

func TestGenerator_StringField(t *testing.T) {
	gen := NewGenerator()

	schema := &model.Schema{Type: "string"}
	result := gen.Generate(schema)

	str, ok := result.(string)
	assert.True(t, ok)
	assert.NotEmpty(t, str)
}

func TestGenerator_NameField(t *testing.T) {
	gen := NewGenerator()

	schema := &model.Schema{
		Type: "object",
		Properties: map[string]*model.Schema{
			"name": {Type: "string"},
		},
		Required: []string{"name"},
	}

	result := gen.Generate(schema)
	obj, ok := result.(map[string]interface{})
	assert.True(t, ok)

	name, ok := obj["name"].(string)
	assert.True(t, ok)
	assert.NotEmpty(t, name)
	assert.True(t, len(name) >= 2, "name should be at least 2 chars")
}

func TestGenerator_EmailField(t *testing.T) {
	gen := NewGenerator()

	schema := &model.Schema{
		Type: "object",
		Properties: map[string]*model.Schema{
			"email": {Type: "string", Format: "email"},
		},
		Required: []string{"email"},
	}

	result := gen.Generate(schema)
	obj, ok := result.(map[string]interface{})
	assert.True(t, ok)

	email, ok := obj["email"].(string)
	assert.True(t, ok)
	assert.Contains(t, email, "@")
}

func TestGenerator_IDField(t *testing.T) {
	gen := NewGenerator()

	schema := &model.Schema{
		Type: "object",
		Properties: map[string]*model.Schema{
			"id": {Type: "integer", Format: "int64", IsInt64: true, IsIDField: true},
		},
		Required: []string{"id"},
	}

	result := gen.Generate(schema)
	obj, ok := result.(map[string]interface{})
	assert.True(t, ok)

	id, ok := obj["id"].(int64)
	assert.True(t, ok)
	assert.True(t, id > 0)
}

func TestGenerator_Enum(t *testing.T) {
	gen := NewGenerator()

	schema := &model.Schema{
		Type: "string",
		Enum: []string{"active", "inactive", "banned"},
	}

	for i := 0; i < 10; i++ {
		result := gen.Generate(schema)
		str, ok := result.(string)
		assert.True(t, ok)
		assert.Contains(t, []string{"active", "inactive", "banned"}, str)
	}
}

func TestGenerator_Array(t *testing.T) {
	gen := NewGenerator()

	schema := &model.Schema{
		Type: "array",
		Items: &model.Schema{
			Type: "string",
		},
	}

	result := gen.Generate(schema)
	arr, ok := result.([]interface{})
	assert.True(t, ok)
	assert.True(t, len(arr) >= 1 && len(arr) <= 5)
}

func TestGenerator_NumberWithMinMax(t *testing.T) {
	gen := NewGenerator()

	min := 10.0
	max := 20.0
	schema := &model.Schema{
		Type: "integer",
		Min:  &min,
		Max:  &max,
	}

	for i := 0; i < 10; i++ {
		result := gen.Generate(schema)
		num, ok := result.(int64)
		assert.True(t, ok)
		assert.True(t, num >= 10 && num <= 20)
	}
}
