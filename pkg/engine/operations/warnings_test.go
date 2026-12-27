package operations

import (
	"context"
	"strconv"
	"sync"
	"testing"

	"github.com/kyverno/chainsaw/pkg/apis"
	"github.com/kyverno/chainsaw/pkg/model"
	"github.com/stretchr/testify/assert"
)

func TestWarnings_IsolatedPerContext(t *testing.T) {
	ctx1 := ResetWarnings(context.Background())
	ctx2 := ResetWarnings(context.Background())

	model.WarningCollectorFromContext(ctx1).Add(1, "a1", "t1")
	model.WarningCollectorFromContext(ctx2).Add(2, "a2", "t2")

	b1 := RegisterWarningsInBindings(ctx1, apis.NewBindings())
	b2 := RegisterWarningsInBindings(ctx2, apis.NewBindings())

	w1, err := b1.Get("$warnings")
	assert.NoError(t, err)
	w2, err := b2.Get("$warnings")
	assert.NoError(t, err)
	w1v, err := w1.Value()
	assert.NoError(t, err)
	w2v, err := w2.Value()
	assert.NoError(t, err)
	assert.Equal(t, []map[string]any{{"code": 1, "agent": "a1", "text": "t1"}}, w1v)
	assert.Equal(t, []map[string]any{{"code": 2, "agent": "a2", "text": "t2"}}, w2v)
}

func TestWarnings_ParallelOperationsDoNotCrossPopulate(t *testing.T) {
	t.Parallel()
	const workers = 2
	const iterations = 200

	start := make(chan struct{})
	errCh := make(chan string, workers)
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		w := w
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < iterations; i++ {
				ctx := ResetWarnings(context.Background())
				collector := model.WarningCollectorFromContext(ctx)
				marker := "worker-" + strconv.Itoa(w)
				collector.Add(w, marker, "msg-"+marker)
				collector.Add(w, marker, "msg-"+marker)
				b := RegisterWarningsInBindings(ctx, apis.NewBindings())
				got, err := b.Get("$warnings")
				if err != nil {
					errCh <- "get warnings: " + err.Error()
					return
				}
				gotV, err := got.Value()
				if err != nil {
					errCh <- "get warnings value: " + err.Error()
					return
				}
				list, ok := gotV.([]map[string]any)
				if !ok {
					errCh <- "warnings has unexpected type"
					return
				}
				if len(list) != 2 {
					errCh <- "unexpected warnings length: " + strconv.Itoa(len(list))
					return
				}
				for _, item := range list {
					if item["code"] != w || item["agent"] != marker || item["text"] != "msg-"+marker {
						errCh <- "cross-populated warnings"
						return
					}
				}
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errCh)
	for msg := range errCh {
		t.Fatal(msg)
	}
}
