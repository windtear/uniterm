package mcp

import "testing"

func TestClassifyCommandWrapperBoundary(t *testing.T) {
	for _, tc := range []struct {
		command string
		want    RiskClass
	}{
		{"sudo", RiskRead},
		{"doas", RiskRead},
		{"nohup", RiskRead},
		{"time", RiskRead},
		{"nice", RiskRead},
		{"env", RiskRead},
		{"sudo env time", RiskRead},
		{"FOO=1 sudo", RiskRead},
		{"echo ok | env", RiskRead},
		{"ls; sudo\n time", RiskRead},
		{"sudo > /tmp/out", RiskWrite},
		{"env > /etc/config", RiskDangerous},
		{"sudo env FOO=1 rm -rf /tmp/out", RiskDangerous},
		{"env FOO=1 chmod 600 /tmp/out", RiskWrite},
	} {
		t.Run(tc.command, func(t *testing.T) {
			if got := classifyCommand(tc.command); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
