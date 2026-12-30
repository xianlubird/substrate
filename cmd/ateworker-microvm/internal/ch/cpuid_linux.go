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
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

// CPUFeatureMask reads KVM's supported CPUID before the worker reports its runtimes.
func CPUFeatureMask() (string, error) {
	f, err := os.OpenFile("/dev/kvm", os.O_RDWR, 0)
	if err != nil {
		return "", err
	}
	defer f.Close()
	// KVM_GET_SUPPORTED_CPUID is _IOWR(KVMIO, 0x05, struct kvm_cpuid2).
	const getSupportedCPUID = 0xc008ae05
	var cpuid struct {
		count, padding uint32
		entries        [256]cpuidEntry
	}
	cpuid.count = uint32(len(cpuid.entries))
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, f.Fd(), getSupportedCPUID, uintptr(unsafe.Pointer(&cpuid))); errno != 0 {
		return "", fmt.Errorf("KVM_GET_SUPPORTED_CPUID: %w", errno)
	}
	if cpuid.count == 0 {
		return "", fmt.Errorf("KVM returned no CPUID entries")
	}
	return featureMask(cpuid.entries[:cpuid.count])
}
