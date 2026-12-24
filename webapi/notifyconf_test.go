package webapi

import (
	"testing"

	"github.com/twsnmp/twsnmpfc/datastore"
)

func TestResolveTestNotifyPassword(t *testing.T) {
	origConf := datastore.NotifyConf
	defer func() {
		datastore.NotifyConf = origConf
	}()

	datastore.NotifyConf = datastore.NotifyConfEnt{
		MailServer: "smtp.example.com:587",
		User:       "alice",
		Password:   "saved-pass",
	}

	tests := []struct {
		name     string
		input    datastore.NotifyConfEnt
		expected string
	}{
		{
			name: "uses saved password when empty and server/user match",
			input: datastore.NotifyConfEnt{
				MailServer: "smtp.example.com:587",
				User:       "alice",
				Password:   "",
			},
			expected: "saved-pass",
		},
		{
			name: "keeps empty password when user differs",
			input: datastore.NotifyConfEnt{
				MailServer: "smtp.example.com:587",
				User:       "bob",
				Password:   "",
			},
			expected: "",
		},
		{
			name: "keeps empty password when server differs",
			input: datastore.NotifyConfEnt{
				MailServer: "other.example.com:587",
				User:       "alice",
				Password:   "",
			},
			expected: "",
		},
		{
			name: "keeps input password when provided",
			input: datastore.NotifyConfEnt{
				MailServer: "smtp.example.com:587",
				User:       "alice",
				Password:   "override-pass",
			},
			expected: "override-pass",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nc := tt.input
			resolveTestNotifyPassword(&nc)
			if nc.Password != tt.expected {
				t.Errorf("Password = %q, want %q", nc.Password, tt.expected)
			}
		})
	}
}
