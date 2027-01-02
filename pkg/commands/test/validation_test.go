package test

import (
	"testing"
	"time"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha2"
	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestValidateConfiguration(t *testing.T) {
	negative := metav1.Duration{Duration: -time.Second}

	tests := []struct {
		name    string
		mutate  func(*v1alpha2.Configuration)
		wantErr string
	}{
		{name: "unset parallel and repeat count"},
		{
			name: "valid parallel and repeat count",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Execution.Parallel = intPtr(2)
				configuration.Spec.Execution.RepeatCount = intPtr(3)
			},
		},
		{
			name: "zero parallel",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Execution.Parallel = intPtr(0)
			},
			wantErr: "invalid parallel 0, must be at least 1",
		},
		{
			name: "negative parallel",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Execution.Parallel = intPtr(-1)
			},
			wantErr: "invalid parallel -1, must be at least 1",
		},
		{
			name: "zero repeat count",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Execution.RepeatCount = intPtr(0)
			},
			wantErr: "invalid repeat count 0, must be at least 1",
		},
		{
			name: "negative repeat count",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Execution.RepeatCount = intPtr(-1)
			},
			wantErr: "invalid repeat count -1, must be at least 1",
		},
		{
			name: "negative apply timeout",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Timeouts.Apply = negative
			},
			wantErr: "invalid apply-timeout -1s, must not be negative",
		},
		{
			name: "negative assert timeout",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Timeouts.Assert = negative
			},
			wantErr: "invalid assert-timeout -1s, must not be negative",
		},
		{
			name: "negative cleanup timeout",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Timeouts.Cleanup = negative
			},
			wantErr: "invalid cleanup-timeout -1s, must not be negative",
		},
		{
			name: "negative delete timeout",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Timeouts.Delete = negative
			},
			wantErr: "invalid delete-timeout -1s, must not be negative",
		},
		{
			name: "negative error timeout",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Timeouts.Error = negative
			},
			wantErr: "invalid error-timeout -1s, must not be negative",
		},
		{
			name: "negative exec timeout",
			mutate: func(configuration *v1alpha2.Configuration) {
				configuration.Spec.Timeouts.Exec = negative
			},
			wantErr: "invalid exec-timeout -1s, must not be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var configuration v1alpha2.Configuration
			if tt.mutate != nil {
				tt.mutate(&configuration)
			}

			err := validateConfiguration(configuration)
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.wantErr)
			}
		})
	}
}

func intPtr(value int) *int {
	return &value
}

