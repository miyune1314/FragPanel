package process

import "strings"

// cleanConsoleLine strips ANSI escape sequences and other control
// characters from a raw process output line. SteamCMD and the CS2 server
// emit colour/reset codes (e.g. "\x1b[0m") even when stdout is a pipe;
// stored verbatim they show up as literal "[0m" noise in the web console,
// in log search results and in copied/exported logs.
func cleanConsoleLine(line string) string {
	if !strings.ContainsAny(line, "\x1b\x07\x08\x0b\x0c\x0e\x0f") && !hasControl(line) {
		return strings.TrimRight(line, " \t\r")
	}
	var b strings.Builder
	b.Grow(len(line))
	for i := 0; i < len(line); {
		c := line[i]
		if c == 0x1b && i+1 < len(line) {
			switch line[i+1] {
			case '[': // CSI: parameters/intermediates then a final byte 0x40-0x7e
				j := i + 2
				for j < len(line) && line[j] >= 0x20 && line[j] <= 0x3f {
					j++
				}
				if j < len(line) {
					j++ // final byte
				}
				i = j
				continue
			case ']': // OSC: terminated by BEL or ST (ESC \)
				j := i + 2
				for j < len(line) {
					if line[j] == 0x07 {
						j++
						break
					}
					if line[j] == 0x1b && j+1 < len(line) && line[j+1] == '\\' {
						j += 2
						break
					}
					j++
				}
				i = j
				continue
			default: // two-byte escape sequence
				i += 2
				continue
			}
		}
		if c < 0x20 && c != '\t' {
			i++ // drop BEL/BS/VT/FF/CR and friends; keep tab
			continue
		}
		if c == 0x7f {
			i++
			continue
		}
		b.WriteByte(c)
		i++
	}
	return strings.TrimRight(b.String(), " \t\r")
}

func hasControl(line string) bool {
	for i := 0; i < len(line); i++ {
		if (line[i] < 0x20 && line[i] != '\t') || line[i] == 0x7f {
			return true
		}
	}
	return false
}
