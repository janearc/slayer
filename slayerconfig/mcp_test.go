package slayerconfig

import (
	"strings"
	"testing"
)

func TestRashMCPServers(t *testing.T) {
	settingsFile(t, "rash-mcp-server refs http://localhost:8101/mcp\n"+
		"rash-mcp-server assets http://[::1]:8102/sse sse\n")
	settings, _, err := Read()
	if err != nil {
		t.Fatal(err)
	}
	servers := settings.RashMCPServers
	if len(servers) != 2 || servers[0].Name != "refs" || servers[0].Transport != "streamable-http" ||
		servers[1].Name != "assets" || servers[1].Transport != "sse" {
		t.Fatalf("wrong servers: %+v", servers)
	}
}

func TestInvalidRashMCPServers(t *testing.T) {
	for _, text := range []string{
		"rash-mcp-server refs http://example.com/mcp",
		"rash-mcp-server refs http://u:p@127.0.0.1/mcp",
		"rash-mcp-server refs http://127.0.0.1/mcp?access_token=hidden",
		"rash-mcp-server refs http://127.0.0.1/mcp pipes",
		"rash-mcp-server refs http://127.0.0.1/mcp\nrash-mcp-server refs http://127.0.0.1/other",
	} {
		t.Run(strings.Split(text, " ")[2], func(t *testing.T) {
			settingsFile(t, text+"\n")
			if _, _, err := Read(); err == nil || !strings.Contains(err.Error(), "rash-mcp-server") {
				t.Fatalf("wanted MCP config error, got %v", err)
			}
		})
	}
}
