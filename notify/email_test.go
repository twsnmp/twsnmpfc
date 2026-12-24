package notify

import (
	"regexp"
	"strings"
	"testing"
)

func TestSanitizeMailHostname(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"normal hostname", "twsnmp-pc", "twsnmp-pc"},
		{"fqdn", "mail.example.com", "mail.example.com"},
		{"japanese hostname", "監視サーバー", defaultMailHostname},
		{"mixed japanese hostname", "PC-日本語", defaultMailHostname},
		{"empty", "", defaultMailHostname},
		{"whitespace only", "   ", defaultMailHostname},
		{"space inside", "my pc", defaultMailHostname},
		{"underscore", "my_pc", defaultMailHostname},
		{"leading hyphen", "-host", defaultMailHostname},
		{"trailing hyphen", "host-", defaultMailHostname},
		{"leading dot", ".host", defaultMailHostname},
		{"trailing dot", "host.", defaultMailHostname},
		{"double dot", "a..b", defaultMailHostname},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizeMailHostname(tt.input)
			if got != tt.expected {
				t.Errorf("sanitizeMailHostname(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestNewMailMsgMessageID(t *testing.T) {
	msg := newMailMsg()
	id := msg.GetMessageID()
	if id == "" {
		t.Fatal("expected non-empty Message-ID")
	}
	pat := regexp.MustCompile(`^<[0-9a-f]+@[A-Za-z0-9.-]+>$`)
	if !pat.MatchString(id) {
		t.Errorf("unexpected Message-ID format: %q", id)
	}
	expectedDomain := "@" + getMailHostname() + ">"
	if !strings.HasSuffix(id, expectedDomain) {
		t.Errorf("Message-ID %q does not end with %q", id, expectedDomain)
	}
}
