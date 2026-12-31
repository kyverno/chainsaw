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
	}, {
		name: "braced dollar escape",
		env:  map[string]string{"$": "ignored"},
		in:   []string{"echo", "${$}"},
		want: []string{"echo", "$"},
	}, {
		name: "braced question special variable",
		env:  map[string]string{},
		in:   []string{"echo", "${?}"},
		want: []string{"echo", "$?"},
	}, {
		name: "braced zero special variable",
		env:  map[string]string{},
		in:   []string{"echo", "${0}"},
		want: []string{"echo", "$0"},
	}, {
		name: "braced nested unknown",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "${UNSET:-${OTHER}-${NAMESPACE}}"},
		want: []string{"echo", "${UNSET:-${OTHER}-${NAMESPACE}}"},
	}, {
		name: "braced nested unknown with dollar escape",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "${UNSET:-${OTHER}-$$}"},
		want: []string{"echo", "${UNSET:-${OTHER}-$$}"},
	}, {
		name: "braced nested unbalanced",
		env:  map[string]string{"NAMESPACE": "foo"},
		in:   []string{"echo", "${UNSET:-${NAMESPACE}"},
		want: []string{"echo", "${UNSET:-${NAMESPACE}"},
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("OUTSIDE", "bar")
			got := Expand(tt.env, tt.in...)
			assert.Equal(t, tt.want, got)
		})
	}
}
