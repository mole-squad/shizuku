package golang

import (
	"slices"
	"testing"
)

func TestAgentConfigAllowsGoModuleHosts(t *testing.T) {
	want := []string{"proxy.golang.org", "sum.golang.org"}
	if got := New().AgentConfig().SandboxAllowedDomains; !slices.Equal(got, want) {
		t.Errorf("SandboxAllowedDomains = %v, want %v", got, want)
	}
}
