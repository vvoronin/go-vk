package vk

import (
	"os"
	"testing"
)

func TestEnumerateInstanceVersionSmoke(t *testing.T) {
	libPath := os.Getenv("GO_VK_SMOKE_LIB")
	if libPath == "" {
		t.Skip("set GO_VK_SMOKE_LIB to a Vulkan shared library path to run this smoke test")
	}

	OverrideDefaultVulkanLibrary(libPath)
	defer OverrideDefaultVulkanLibrary("")

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("EnumerateInstanceVersion panicked: %v", r)
		}
	}()

	version, err := EnumerateInstanceVersion()
	if err != nil {
		t.Fatalf("EnumerateInstanceVersion returned error: %v", err)
	}
	if version == 0 {
		t.Fatal("EnumerateInstanceVersion returned version 0")
	}
}
