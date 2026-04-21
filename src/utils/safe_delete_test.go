package utils

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsEmpty(t *testing.T) {
	// Pointer
	assert.Equal(t, IsEmpty(nil), true)
	assert.Equal(t, IsEmpty(&[]string{}), false)

	// Number
	assert.Equal(t, IsEmpty(0), true)
	assert.Equal(t, IsEmpty(1), false)

	// String
	assert.Equal(t, IsEmpty(""), true)
	assert.Equal(t, IsEmpty("test"), false)

	// Complex
	assert.Equal(t, IsEmpty(complex(0, 0)), true)
	assert.Equal(t, IsEmpty(complex(0, 1)), false)

	// Map
	assert.Equal(t, IsEmpty(map[string]int{}), true)
	assert.Equal(t, IsEmpty(map[string]int{"a": 1}), false)

	// Slice
	assert.Equal(t, IsEmpty([]string{}), true)
	assert.Equal(t, IsEmpty([]string{""}), false)
}

func TestIterateStruct(t *testing.T) {
	type Another struct {
		Var3 int
	}

	type Inner struct {
		Var1 string
		Var2 Another
	}
	type Outer struct {
		Inner
		Var4 bool
	}

	ans := []string{"Inner", "Var1", "Var2", "Var3", "Var4"}
	i := 0
	IterateStruct(Outer{
		Inner: Inner{
			Var1: "1",
			Var2: struct {
				Var3 int
			}{2},
		},
		Var4: false,
	}, func(field reflect.StructField) bool {
		assert.Equal(t, ans[i], field.Name)
		i += 1
		return false
	})
}
