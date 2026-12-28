package context

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	tclock "k8s.io/utils/clock/testing"
)

func TestWithCurrentCluster(t *testing.T) {
	clock := tclock.NewFakePassiveClock(time.Time{})
	tests := []struct {
		name      string
		cluster   string
		wantError bool
	}{{
		name:      "named cluster that is not registered",
		cluster:   "my-cluster",
		wantError: true,
	}, {
		name:      "default (empty) cluster name",
		cluster:   "",
		wantError: false,
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tc := EmptyContext(clock)
			_, err := WithCurrentCluster(tc, tt.cluster)
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
