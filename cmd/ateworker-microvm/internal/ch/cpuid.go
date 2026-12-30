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

import (
	"fmt"
	"strings"

	"go.ate.dev/substrate/internal/hardware"
)

// cpuidEntry matches struct kvm_cpuid_entry2 in linux/kvm.h on x86.
type cpuidEntry struct {
	function, index, flags uint32
	eax, ebx, ecx, edx     uint32
	padding                [3]uint32
}

// featureMask follows Cloud Hypervisor v53.0's required_common_cpuid_updates
// and checked_feature_entry_list for KVM with the host profile, AMX and
// Hyper-V off. The 12 BitwiseSubset registers use all 384 bits.
// Changing the layout or masking rules requires a new schema version or
// attribute key so workers never compare incompatible masks.
func featureMask(entries []cpuidEntry) (string, error) {
	var bits [12]uint32
	// Cloud Hypervisor uses the first matching leaf and subleaf.
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		switch {
		case e.function == 1 && e.index == 0:
			bits[0] = e.ecx | 1<<31 | 1<<24 // hypervisor, TSC deadline
			bits[1] = e.edx | 1<<12         // MTRR
		case e.function == 7 && e.index == 0:
			bits[2], bits[3] = e.ebx, e.ecx
			bits[4] = e.edx &^ (1<<22 | 1<<24 | 1<<25) // AMX BF16, TILE, INT8
		case e.function == 7 && e.index == 1:
			bits[5] = e.eax &^ (1 << 21) // AMX FP16
		case e.function == 0x80000001 && e.index == 0:
			bits[6], bits[7] = e.ecx, e.edx
		case e.function == 0x40000001 && e.index == 0:
			bits[8] = e.eax | 1<<15 // KVM_FEATURE_MSI_EXT_DEST_ID
			bits[9], bits[10], bits[11] = e.ebx, e.ecx, e.edx
		}
	}
	blocks := make([]string, len(bits))
	for i, v := range bits {
		blocks[i] = fmt.Sprintf("0x%08x", v)
	}
	return hardware.EncodeCPUFeatureMask(strings.Join(blocks, ","))
}
