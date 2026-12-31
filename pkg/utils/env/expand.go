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
			end := strings.IndexByte(arg[i+2:], '}')
			if end < 0 {
				// no closing brace, leave the rest unchanged
				expanded.WriteString(arg[i:])
				i = len(arg)
				continue
			}
			end += i + 2
			if value, found := lookup(env, arg[i+2:end]); found {
				expanded.WriteString(value)
			} else {
				// preserve unknown braced references byte for byte,
				// including shell syntax such as ${VAR:-default}
				expanded.WriteString(arg[i : end+1])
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
