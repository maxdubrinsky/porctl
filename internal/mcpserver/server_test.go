package mcpserver

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rpc.cafe/porctl/porkbun"
)

func newTestMCPSession(t *testing.T, handler http.HandlerFunc) *mcp.ClientSession {
	t.Helper()
	api := httptest.NewServer(handler)
	t.Cleanup(api.Close)

	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "porctl-test", Version: "test"}, nil)
	registerTools(server, porkbun.NewClient("pk_test", "sk_test", porkbun.WithBaseURL(api.URL)))
	client := mcp.NewClient(&mcp.Implementation{Name: "client-test", Version: "test"}, nil)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("connect MCP server: %v", err)
	}
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect MCP client: %v", err)
	}
	t.Cleanup(func() {
		if err := clientSession.Close(); err != nil {
			t.Errorf("close MCP client: %v", err)
		}
		if err := serverSession.Wait(); err != nil {
			t.Errorf("wait for MCP server: %v", err)
		}
	})
	return clientSession
}

func callTool(t *testing.T, session *mcp.ClientSession, name string, arguments any) map[string]any {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	if result.IsError {
		t.Fatalf("call %s returned tool error: %+v", name, result.Content)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var output map[string]any
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatalf("decode structured content: %v", err)
	}
	return output
}

func TestMCPRegisteredToolSurface(t *testing.T) {
	session := newTestMCPSession(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("tool discovery should not call the Porkbun API")
		io.WriteString(w, `{"status":"SUCCESS"}`)
	})

	result, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range result.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" {
			t.Errorf("tool %s has no description", tool.Name)
		}
	}
	sort.Strings(names)
	for i := 1; i < len(names); i++ {
		if names[i-1] == names[i] {
			t.Errorf("duplicate registered tool %q", names[i])
		}
	}
	for _, name := range []string{"porkbun_ping", "porkbun_dns_list", "porkbun_hosting_plans", "porkbun_sandbox_mock_list"} {
		found := false
		for _, got := range names {
			found = found || got == name
		}
		if !found {
			t.Errorf("missing registered tool %q", name)
		}
	}
}

func TestMCPDNSListFiltersAndDecodesResult(t *testing.T) {
	session := newTestMCPSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dns/retrieve/example.com" {
			t.Errorf("API path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","records":[
			{"id":"1","name":"example.com","type":"A","content":"192.0.2.1","ttl":"600","prio":null,"notes":null},
			{"id":"2","name":"www.example.com","type":"A","content":"192.0.2.2","ttl":600,"prio":null,"notes":null},
			{"id":"3","name":"www.example.com","type":"TXT","content":"verification","ttl":600,"prio":null,"notes":null}
		]}`)
	})

	output := callTool(t, session, "porkbun_dns_list", map[string]any{
		"domain": "example.com",
		"type":   "a",
		"name":   "www",
	})
	records, ok := output["records"].([]any)
	if !ok || len(records) != 1 {
		t.Fatalf("filtered records = %#v, want one record", output["records"])
	}
	record := records[0].(map[string]any)
	if record["id"] != "2" || record["type"] != "A" {
		t.Errorf("filtered record = %#v", record)
	}
}

func TestMCPToolPropagatesAPIError(t *testing.T) {
	session := newTestMCPSession(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"status":"ERROR","message":"Invalid domain.","code":"INVALID_DOMAIN"}`)
	})

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "porkbun_dns_list",
		Arguments: map[string]any{"domain": "invalid"},
	})
	if err != nil {
		t.Fatalf("tool call returned protocol error instead of tool error: %v", err)
	}
	if !result.IsError {
		t.Fatalf("tool result IsError = false, want true: %+v", result.Content)
	}
}

func TestMatchName(t *testing.T) {
	tests := []struct {
		fqdn, sub, domain string
		want              bool
	}{
		{fqdn: "example.com", sub: "", domain: "example.com", want: true},
		{fqdn: "EXAMPLE.COM", sub: "@", domain: "example.com", want: true},
		{fqdn: "www.example.com", sub: "www", domain: "example.com", want: true},
		{fqdn: "www.example.com", sub: "www.", domain: "example.com", want: true},
		{fqdn: "WWW.EXAMPLE.COM", sub: "www", domain: "Example.Com", want: true},
		{fqdn: "www.example.com", sub: "api", domain: "example.com", want: false},
		{fqdn: "example.com", sub: "www", domain: "example.com", want: false},
		{fqdn: "www.example.com.evil.test", sub: "www", domain: "example.com", want: false},
	}
	for _, tt := range tests {
		if got := matchName(tt.fqdn, tt.sub, tt.domain); got != tt.want {
			t.Errorf("matchName(%q, %q, %q) = %v, want %v", tt.fqdn, tt.sub, tt.domain, got, tt.want)
		}
	}
}
