package context

import (
	"testing"

	"github.com/kyverno/chainsaw/pkg/engine/clusters"
	"github.com/stretchr/testify/assert"
	"k8s.io/utils/clock"
)

func TestWithCurrentCluster(t *testing.T) {
	tc := EmptyContext(clock.RealClock{})
	tc = tc.WithCluster("known", clusters.NewClusterFromKubeconfig("kubeconfig", ""))
	t.Run("unknown cluster", func(t *testing.T) {
		_, err := WithCurrentCluster(tc, "missing")
		assert.ErrorContains(t, err, `cluster "missing" not found`)
	})
}
