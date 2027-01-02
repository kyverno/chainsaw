package templating

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_convertMap(t *testing.T) {
	tests := []struct {
		name string
		in   any
		out  map[string]any
	}{{
		name: "nil",
	}, {
		name: "int",
		in:   42,
	}, {
		name: "ok",
		in: map[any]any{
			"foo": "bar",
		},
		out: map[string]any{
			"foo": "bar",
		},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertMap(tt.in)
			assert.NoError(t, err)
			assert.Equal(t, tt.out, got)
		})
	}
}

func Test_convertSlice(t *testing.T) {
	tests := []struct {
		name string
		in   any
		out  []any
	}{{
		name: "nil",
	}, {
		name: "int",
		in:   42,
	}, {
		name: "ok",
		in: []any{
			map[any]any{
				"foo": "bar",
			},
		},
		out: []any{
			map[string]any{
				"foo": "bar",
			},
		},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertSlice(tt.in)
			assert.NoError(t, err)
			assert.Equal(t, tt.out, got)
		})
	}
}

func Test_convert(t *testing.T) {
	tests := []struct {
		name string
		in   any
		out  any
	}{{
		name: "nil",
	}, {
		name: "int",
		in:   42,
		out:  42,
	}, {
		name: "slice",
		in: []any{
			map[any]any{
				"foo": "bar",
			},
		},
		out: []any{
			map[string]any{
				"foo": "bar",
			},
		},
	}, {
		name: "ok",
		in: map[any]any{
			"foo": "bar",
		},
		out: map[string]any{
			"foo": "bar",
		},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convert(tt.in)
			assert.NoError(t, err)
			assert.Equal(t, tt.out, got)
		})
	}
}

func Test_convertMapNonStringKeys(t *testing.T) {
	in := map[any]any{
		1:    "one",
		true: "yes",
		"nested": map[any]any{
			2: "two",
		},
		"list": []any{
			map[any]any{
				3: "three",
			},
		},
	}
	got, err := convertMap(in)
	assert.NoError(t, err)
	assert.Equal(t, map[string]any{
		"1":    "one",
		"true": "yes",
		"nested": map[string]any{
			"2": "two",
		},
		"list": []any{
			map[string]any{
				"3": "three",
			},
		},
	}, got)
}

func Test_convertMapKeyCollision(t *testing.T) {
	got, err := convertMap(map[any]any{
		1:   "int",
		"1": "string",
	})
	assert.ErrorContains(t, err, "duplicate key \"1\" after conversion")
	assert.Nil(t, got)

	_, err = convert(map[string]any{
		"list": []any{
			map[any]any{
				1:   "int",
				"1": "string",
			},
		},
	})
	assert.ErrorContains(t, err, "duplicate key \"1\" after conversion")
}

func Test_convertNestedStringMap(t *testing.T) {
	inner := map[any]any{
		1:    "one",
		true: "yes",
	}
	in := map[any]any{
		"outer": map[string]any{
			"inner": inner,
			"list": []any{
				map[any]any{
					2: "two",
				},
			},
		},
	}
	got, err := convertMap(in)
	assert.NoError(t, err)
	assert.Equal(t, map[string]any{
		"outer": map[string]any{
			"inner": map[string]any{
				"1":    "one",
				"true": "yes",
			},
			"list": []any{
				map[string]any{
					"2": "two",
				},
			},
		},
	}, got)
	// the nested string-key map is copied, so the input is left unchanged
	assert.Equal(t, inner, in["outer"].(map[string]any)["inner"])
}
