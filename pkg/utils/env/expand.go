package env

import (
	"os"
	"strings"
)

func Expand(env map[string]string, in ...string) []string {
	var args []string
	for _, arg := range in {
		args = append(args, expand(arg, env))
	}
	return args
}

// expand replaces known variables with their values and leaves unknown
// variables unchanged. It cannot use os.Expand for this: os.Expand strips
// the braces from braced references before calling its mapping function, so
// an unknown ${VAR} would come back as $VAR and shell syntax such as
// ${VAR:-default} would be destroyed.
func expand(arg string, env map[string]string) string {
	var expanded strings.Builder
	for i := 0; i < len(arg); {
		if arg[i] != '$' {
			expanded.WriteByte(arg[i])
			i++
			continue
		}
		if i+1 >= len(arg) {
			expanded.WriteByte('$')
			i++
			continue
		}
		switch {
		case arg[i+1] == '$':
			// $$ becomes $
			expanded.WriteByte('$')
			i += 2
		case arg[i+1] == '{':
			end := matchingBrace(arg, i)
			if end < 0 {
				// no closing brace, leave the rest unchanged
				expanded.WriteString(arg[i:])
				i = len(arg)
				continue
			}
			key := arg[i+2 : end]
			switch {
			case key == "$":
				// ${$} keeps the previous os.Expand escape behaviour,
				// regardless of any value mapped for "$".
				expanded.WriteByte('$')
			case len(key) == 1 && isShellSpecialVar(key[0]):
				// One-character special variables such as ${?} and ${0}
				// keep the previous os.Expand semantics: expand a mapped
				// value if present, otherwise drop the braces.
				if value, found := lookup(env, key); found {
					expanded.WriteString(value)
				} else {
					expanded.WriteByte('$')
					expanded.WriteString(key)
				}
			default:
				if value, found := lookup(env, key); found {
					expanded.WriteString(value)
				} else {
					// preserve unknown braced references byte for byte,
					// including shell syntax such as ${VAR:-default}
					expanded.WriteString(arg[i : end+1])
				}
			}
			i = end + 1
		case isShellSpecialVar(arg[i+1]):
			if value, found := lookup(env, arg[i+1:i+2]); found {
				expanded.WriteString(value)
			} else {
				expanded.WriteString(arg[i : i+2])
			}
			i += 2
		case isAlphaNum(arg[i+1]):
			j := i + 1
			for j < len(arg) && isAlphaNum(arg[j]) {
				j++
			}
			if value, found := lookup(env, arg[i+1:j]); found {
				expanded.WriteString(value)
			} else {
				expanded.WriteString(arg[i:j])
			}
			i = j
		default:
			expanded.WriteByte('$')
			i++
		}
	}
	return expanded.String()
}

// matchingBrace returns the index of the brace matching the braced reference
// starting at start (where arg[start:start+2] is "${"), or -1 if there is
// none. Only nested "${" sequences increase the depth, so a nested reference
// such as the one in ${UNSET:-${OTHER}-${NAMESPACE}} is part of the outer
// reference and the whole of it can be preserved byte for byte; plain braces
// do not affect the scan.
func matchingBrace(arg string, start int) int {
	depth := 1
	for i := start + 2; i < len(arg); {
		switch {
		case arg[i] == '$' && i+1 < len(arg) && arg[i+1] == '{':
			depth++
			i += 2
		case arg[i] == '}':
			depth--
			if depth == 0 {
				return i
			}
			i++
		default:
			i++
		}
	}
	return -1
}

func lookup(env map[string]string, key string) (string, bool) {
	// check the env map first
	if value, found := env[key]; found {
		return value, true
	}
	// check the env vars
	return os.LookupEnv(key)
}

// isShellSpecialVar reports whether c is a special shell variable, matching
// the variables os.Expand recognises.
func isShellSpecialVar(c byte) bool {
	switch c {
	case '*', '#', '$', '@', '!', '?', '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return true
	}
	return false
}

func isAlphaNum(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}
