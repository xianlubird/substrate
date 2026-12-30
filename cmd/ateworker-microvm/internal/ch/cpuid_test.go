// Copyright 2026 The Agent Substrate Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ch

import "testing"

func TestFeatureMask(t *testing.T) {
	// The two hosts share family 6, model 85. Only the 6242 exposes VNNI.
	// Only the 6130 exposes HLE and RTM.
	for _, tc := range []struct {
		name     string
		ebx, ecx uint32
		want     string
	}{
		{"6242", 0xd19f67eb, 0x80c, "100fefb2c1008000000012100000000bc0004000000080cd19f67eb0f8bfbfff7fab223"},
		{"6130", 0xd19f6ffb, 0xc, "100fefb2c1008000000012100000000bc0004000000000cd19f6ffb0f8bfbfff7fab223"},
	} {
		got, err := featureMask([]cpuidEntry{
			{function: 1, ecx: 0x76fab223, edx: 0x0f8bfbff},
			{function: 7, ebx: tc.ebx, ecx: tc.ecx, edx: 0xbc000400},
			{function: 0x80000001, ecx: 0x121, edx: 0x2c100800},
			{function: 0x40000001, eax: 0x1007efb},
		})
		if err != nil || got != tc.want {
			t.Errorf("%s: got %q, %v, want %q", tc.name, got, err, tc.want)
		}
	}
}

func TestFeatureMaskSubleaves(t *testing.T) {
	got, err := featureMask([]cpuidEntry{
		{function: 7, edx: 0x03400001},
		{function: 7, index: 1, eax: 0x00200002},
		{function: 0x40000001, ebx: 3, ecx: 4, edx: 5},
	})
	// AMX bits are masked. The KVM registers occupy the highest four blocks.
	const want = "50000000400000003000080000000000000000000000000020000000100000000000000000000000000000000"
	if err != nil || got != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}
