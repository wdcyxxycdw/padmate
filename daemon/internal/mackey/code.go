// Package mackey maps padmate physical keys to macOS virtual key codes.
package mackey

import (
	"strings"

	"github.com/wdcyxxycdw/padmate/daemon/internal/keys"
)

var names = [128]string{
	0: "A", 1: "S", 2: "D", 3: "F", 4: "H", 5: "G", 6: "Z", 7: "X", 8: "C", 9: "V",
	11: "B", 12: "Q", 13: "W", 14: "E", 15: "R", 16: "Y", 17: "T", 18: "1", 19: "2",
	20: "3", 21: "4", 22: "6", 23: "5", 24: "=", 25: "9", 26: "7", 27: "-", 28: "8", 29: "0",
	30: "]", 31: "O", 32: "U", 33: "[", 34: "I", 35: "P", 36: "Enter", 37: "L", 38: "J", 39: "'",
	40: "K", 41: ";", 42: "\\", 43: ",", 44: "/", 45: "N", 46: "M", 47: ".", 48: "Tab", 49: "Space",
	50: "`", 51: "Backspace", 53: "Esc", 54: "RWin", 55: "LWin", 56: "LShift", 57: "CapsLock", 58: "LAlt", 59: "LCtrl",
	60: "RShift", 61: "RAlt", 62: "RCtrl", 64: "F17", 65: "NumDecimal", 67: "NumMultiply", 69: "NumAdd",
	75: "NumDivide", 76: "NumEnter", 78: "NumSubtract", 79: "F18", 80: "F19",
	82: "Num0", 83: "Num1", 84: "Num2", 85: "Num3", 86: "Num4", 87: "Num5", 88: "Num6", 89: "Num7", 90: "F20", 91: "Num8", 92: "Num9",
	96: "F5", 97: "F6", 98: "F7", 99: "F3", 100: "F8", 101: "F9", 103: "F11", 105: "F13", 106: "F16", 107: "F14",
	109: "F10", 111: "F12", 113: "F15", 115: "Home", 116: "PageUp", 117: "Delete", 118: "F4", 119: "End",
	120: "F2", 121: "PageDown", 122: "F1", 123: "Left", 124: "Right", 125: "Down", 126: "Up",
}

func identity(k keys.Key) keys.USMapping {
	u := k.US()
	u.VK = 0
	u.Shift = false
	return u
}

var codes = func() map[keys.USMapping]int {
	m := map[keys.USMapping]int{}
	for i, n := range names {
		if k, ok := keys.Lookup(n); ok {
			m[identity(k)] = i
		}
	}
	return m
}()

// Code resolves character and physical names to the same key position.
func Code(k keys.Key) (int, bool) {
	c, ok := codes[identity(k)]
	return c, ok
}

// Main excludes modifier keys and caps lock from shortcut recording.
func Main(code int) string {
	if code < 0 || code >= len(names) || code >= 54 && code <= 62 {
		return ""
	}
	return names[code]
}

// Shortcut stores a physical key and the Control, Option, Shift and Command
// bits. The high bit distinguishes a shortcut from a legacy preset index.
func Shortcut(value int) (keys.Chord, bool) {
	name := Main(value & 255)
	if value&^0xfff != 0x10000 || name == "" {
		return keys.Chord{}, false
	}
	var b strings.Builder
	for i, prefix := range []string{"Ctrl+", "Alt+", "Shift+", "Win+"} {
		if value&(256<<i) != 0 {
			b.WriteString(prefix)
		}
	}
	b.WriteString(name)
	c, err := keys.Parse(b.String())
	return c, err == nil
}
