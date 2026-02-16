package builder

import (
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
)

func TestImagePullPolicy(t *testing.T) {
	tests := []struct {
		image    string
		expected corev1.PullPolicy
	}{
		{"nginx", corev1.PullAlways},
		{"nginx:latest", corev1.PullAlways},
		{"nginx:1.25", corev1.PullIfNotPresent},
		{"nginx:stable-alpine", corev1.PullIfNotPresent},
		{"registry.example.com/app", corev1.PullAlways},
		{"registry.example.com/app:latest", corev1.PullAlways},
		{"registry.example.com/app:v1.0.0", corev1.PullIfNotPresent},
		{"registry.example.com:5000/app", corev1.PullAlways},
		{"registry.example.com:5000/app:latest", corev1.PullAlways},
		{"registry.example.com:5000/app:v2", corev1.PullIfNotPresent},
		{"nginx@sha256:abcdef1234567890", corev1.PullIfNotPresent},
	}

	for _, tt := range tests {
		t.Run(tt.image, func(t *testing.T) {
			require.Equal(t, tt.expected, imagePullPolicy(tt.image))
		})
	}
}
