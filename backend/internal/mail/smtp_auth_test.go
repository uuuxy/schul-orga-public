package mail

import (
	"testing"
)

func TestLoginAuth(t *testing.T) {
	username := "testuser"
	password := "testpass"

	auth := LoginAuth(username, password)
	if auth == nil {
		t.Fatal("LoginAuth returned nil")
	}

	mech, resp, err := auth.Start(nil)
	if err != nil {
		t.Errorf("Start() returned error: %v", err)
	}
	if mech != "LOGIN" {
		t.Errorf("Start() mech = %v, want %v", mech, "LOGIN")
	}
	if len(resp) != 0 {
		t.Errorf("Start() resp = %v, want empty", resp)
	}

	tests := []struct {
		name       string
		fromServer []byte
		more       bool
		wantResp   []byte
		wantErr    bool
	}{
		{
			name:       "Plaintext username prompt",
			fromServer: []byte("Username:"),
			more:       true,
			wantResp:   []byte(username),
			wantErr:    false,
		},
		{
			name:       "Plaintext password prompt",
			fromServer: []byte("Password:"),
			more:       true,
			wantResp:   []byte(password),
			wantErr:    false,
		},
		{
			name:       "Invalid prompt",
			fromServer: []byte("invalid"),
			more:       true,
			wantResp:   nil,
			wantErr:    true,
		},
		{
			name:       "No more",
			fromServer: nil,
			more:       false,
			wantResp:   nil,
			wantErr:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := auth.Next(tt.fromServer, tt.more)
			if (err != nil) != tt.wantErr {
				t.Errorf("Next() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if string(resp) != string(tt.wantResp) {
				t.Errorf("Next() resp = %v, want %v", string(resp), string(tt.wantResp))
			}
		})
	}
}
