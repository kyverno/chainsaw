package env

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExpand(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		in   []string
		want []string
	}{{
		name: "nil",
		env:  nil,
		in:   []string{"echo", "$NAMESPACE"},
		want: []string{"echo", "$NAMESPACE"},
	}, {
		name: "empty",
		env:  map[string]string{},
		in:   []string{"echo", "$NAMESPACE"},
		want: []string{"echo", "$NAMESPACE"},
	}, {
		name: "expand",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "$NAMESPACE"},
		want: []string{"echo", "foo"},
	}, {
		name: "escape",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "$$NAMESPACE"},
		want: []string{"echo", "$NAMESPACE"},
	}, {
		name: "escape",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "DO $$ END", "$$$$", "$$literal"},
		want: []string{"echo", "DO $ END", "$$", "$literal"},
	}, {
		name: "external",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "$OUTSIDE"},
		want: []string{"echo", "bar"},
	}, {
		name: "braced expand",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "${NAMESPACE}"},
		want: []string{"echo", "foo"},
	}, {
		name: "braced unknown",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "${UNSET_VAR}", "prefix-${UNSET_VAR}-suffix"},
		want: []string{"echo", "${UNSET_VAR}", "prefix-${UNSET_VAR}-suffix"},
	}, {
		name: "braced unknown with default",
		env:  map[string]string{},
		in:   []string{"echo", "${UNSET_VAR:-default}"},
		want: []string{"echo", "${UNSET_VAR:-default}"},
	}, {
		name: "braced shell syntax",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "${NAMESPACE:-default}"},
		want: []string{"echo", "${NAMESPACE:-default}"},
	}, {
		name: "braced known and unknown",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "${NAMESPACE}-${UNSET_VAR}"},
		want: []string{"echo", "foo-${UNSET_VAR}"},
	}, {
		name: "braced malformed",
		env:  map[string]string{},
		in:   []string{"echo", "${}", "${UNSET_VAR"},
		want: []string{"echo", "${}", "${UNSET_VAR"},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("OUTSIDE", "bar")
			got := Expand(tt.env, tt.in...)
			assert.Equal(t, tt.want, got)
		})
	}
}
