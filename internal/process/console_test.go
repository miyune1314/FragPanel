package process

import (
	"reflect"
	"testing"
)

func TestCleanConsoleLineStripsANSI(t *testing.T) {
	cases := map[string]string{
		"\x1b[0mSuccess! App '730' fully installed.":          "Success! App '730' fully installed.",
		"Connecting anonymously to Steam Public...\x1b[0mOK":  "Connecting anonymously to Steam Public...OK",
		"\x1b[1;32mOK\x1b[0m":                                 "OK",
		"\x1b]0;window title\x07plain":                        "plain",
		"\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\": "link",
		"plain line":               "plain line",
		"trailing spaces   ":       "trailing spaces",
		"tab\tkept":                "tab\tkept",
		"bell\x07and\x08backspace": "bellandbackspace",
		"中文日志\x1b[0m正常":            "中文日志正常",
		"\x1b[0m":                  "",
		"Update state (0x5) verifying install, progress: 7.19": "Update state (0x5) verifying install, progress: 7.19",
	}
	for in, want := range cases {
		if got := cleanConsoleLine(in); got != want {
			t.Errorf("cleanConsoleLine(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLineWriterSplitsCarriageReturnProgress(t *testing.T) {
	var got []string
	w := &lineWriter{emit: func(line string) { got = append(got, line) }}
	// SteamCMD-style progress rewrites, a CRLF line and a plain LF line,
	// split across writes to exercise the buffering.
	for _, chunk := range []string{
		"progress: 1.69\rprogress: 3.54\r",
		"progress: 5.37\r\n",
		"Success! App '730' fully installed.\n",
		"\n",
		"tail without newline",
	} {
		if _, err := w.Write([]byte(chunk)); err != nil {
			t.Fatal(err)
		}
	}
	w.Close()
	want := []string{
		"progress: 1.69",
		"progress: 3.54",
		"progress: 5.37",
		"Success! App '730' fully installed.",
		"",
		"tail without newline",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("lines = %q, want %q", got, want)
	}
}
