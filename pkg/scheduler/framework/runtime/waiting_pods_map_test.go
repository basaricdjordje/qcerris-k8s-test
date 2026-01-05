/*
Copyright 2025 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package runtime

import (
	"testing"
	"time"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestWaitingPod_ReturnFalseOnAllowed(t *testing.T) {
	tests := []struct {
		name       string
		action     func(wp *waitingPod) bool
		actionName string
	}{
		{
			name: "Preempt returns false on allowed pod",
			action: func(wp *waitingPod) bool {
				return wp.Preempt("preemption-plugin", "preempted")
			},
			actionName: "Preempt",
		},
		{
			name: "Reject returns false on allowed pod",
			action: func(wp *waitingPod) bool {
				return wp.Reject("reject-plugin", "rejected")
			},
			actionName: "Reject",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pod := &v1.Pod{
				ObjectMeta: metav1.ObjectMeta{
					Name: "test-pod",
					UID:  "test-uid",
				},
			}
			wp := newWaitingPod(pod, map[string]time.Duration{"plugin1": 10 * time.Second})

			// 1. Simulate Allow from Plugin
			wp.Allow("plugin1")

			// 2. Perform Action
			if success := tt.action(wp); success {
				t.Errorf("Expected %s to return false (failed), but it returned true (success)", tt.actionName)
			}

			// 3. Check what signal the pod received (should be Success from Allow)
			select {
			case status := <-wp.s:
				if !status.IsSuccess() {
					t.Errorf("Expected Pod to stay Allowed (Success), but got status: %v", status)
				}
			default:
				t.Fatal("No status received")
			}
		})
	}
}
