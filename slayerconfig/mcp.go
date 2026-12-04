package slayerconfig

import (
	"errors"
	"net"
	"net/url"
	"regexp"
	"strings"

	"github.com/janearc/puzzlemouth/config"
)

// MCPServer is a named ToolHive proxy on this machine.
type MCPServer struct {
	Name, URL, Transport string
}

var mcpServerName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

// SetLine reads a name, URL and optional transport via Puzzlemouth.
func (server *MCPServer) SetLine(line config.Line) error {
	name, endpoint := line.Words[0], line.Words[1]
	if !mcpServerName.MatchString(name) {
		return errors.New("expected a server name with letters, numbers, hyphens or underscores")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Scheme != "http" || parsed.User != nil ||
		parsed.Fragment != "" || parsed.RawQuery != "" || parsed.ForceQuery ||
		!LoopbackHost(parsed.Hostname()) {
		return errors.New("expected a loopback HTTP MCP URL without credentials, query or fragment")
	}
	transport := "streamable-http"
	if len(line.Words) == 3 {
		transport = line.Words[2]
	}
	if transport != "streamable-http" && transport != "sse" {
		return errors.New("expected streamable-http or sse as the MCP transport")
	}
	*server = MCPServer{Name: name, URL: parsed.String(), Transport: transport}
	return nil
}

// LoopbackHost reports whether host denotes the local loopback interface.
func LoopbackHost(host string) bool {
	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}
