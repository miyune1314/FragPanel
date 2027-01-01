package instance

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPublicRedactsSecrets(t *testing.T) {
	item := Instance{
		Name: "match", Dir: "/srv/cs2", Port: 27015,
		RCONPassword: "rcon-secret", GSLT: "gslt-secret",
		Args: []string{"-dedicated", "+sv_setsteamaccount", "gslt-secret",
			"-usercon", "+rcon_password", "rcon-secret",
			"+sv_password", "play-secret", "+map", "de_dust2", "rcon-secret"},
	}
	public := item.Public()
	if public.GSLT != RedactedPlaceholder || !public.HasGSLT {
		t.Fatalf("gslt = %q hasGslt=%v, want redacted+true", public.GSLT, public.HasGSLT)
	}
	if public.RCONPassword != "" || !public.HasRCONPassword {
		t.Fatalf("rconPassword = %q has=%v, want empty+true", public.RCONPassword, public.HasRCONPassword)
	}
	raw, err := json.Marshal(public)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"rcon-secret", "gslt-secret", "play-secret"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("public response leaks %q: %s", secret, raw)
		}
	}
	wantArgs := []string{"-dedicated", "+sv_setsteamaccount", "***",
		"-usercon", "+rcon_password", "***",
		"+sv_password", "***", "+map", "de_dust2", "***"}
	if strings.Join(public.Args, " ") != strings.Join(wantArgs, " ") {
		t.Fatalf("args = %v, want %v", public.Args, wantArgs)
	}
	// The stored instance is untouched.
	if item.GSLT != "gslt-secret" || item.Args[2] != "gslt-secret" {
		t.Fatalf("Public mutated the instance: %#v", item)
	}

	empty := Instance{Name: "x"}.Public()
	if empty.GSLT != "" || empty.HasGSLT || empty.HasRCONPassword {
		t.Fatalf("empty secrets public = %#v", empty)
	}
}

func TestRestoreRedactedArgs(t *testing.T) {
	stored := []string{"-dedicated", "+sv_setsteamaccount", "gslt-1",
		"+rcon_password", "rcon-1", "+map", "de_dust2"}
	cases := []struct {
		name     string
		incoming []string
		want     []string
	}{
		{
			name:     "form round trip keeps secrets",
			incoming: []string{"-dedicated", "+sv_setsteamaccount", "***", "+rcon_password", "***", "+map", "de_mirage"},
			want:     []string{"-dedicated", "+sv_setsteamaccount", "gslt-1", "+rcon_password", "rcon-1", "+map", "de_mirage"},
		},
		{
			name:     "changed secret passes through",
			incoming: []string{"+sv_setsteamaccount", "gslt-2"},
			want:     []string{"+sv_setsteamaccount", "gslt-2"},
		},
		{
			name:     "removed flag stays removed",
			incoming: []string{"-dedicated", "+map", "de_dust2"},
			want:     []string{"-dedicated", "+map", "de_dust2"},
		},
		{
			name:     "equals form restored",
			incoming: []string{"+rcon_password=***"},
			want:     []string{"+rcon_password=rcon-1"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RestoreRedactedArgs(tc.incoming, stored)
			if strings.Join(got, " ") != strings.Join(tc.want, " ") {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
	// No stored counterpart: the placeholder pair is dropped, never kept.
	got := RestoreRedactedArgs([]string{"-dedicated", "+sv_setsteamaccount", "***"}, nil)
	if strings.Join(got, " ") != "-dedicated" {
		t.Fatalf("orphan placeholder kept: %v", got)
	}
}
