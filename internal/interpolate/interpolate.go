package interpolate

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

var varRegex = regexp.MustCompile(`\{\{\s*([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*)\s*\}\}`)

// Source resolves a single prefix key. exists reports whether the source
// owns the key; an error means the source owns it but could not resolve it
type Source func(ctx context.Context, key string) (value string, exists bool, err error)

// MapSource resolves `<prefix>.<key>` against src
func MapSource(prefix string, src map[string]string) Source {
	return func(ctx context.Context, key string) (string, bool, error) {
		pre, token, _ := strings.Cut(key, ".")

		if pre != prefix {
			return "", false, nil
		}

		if val, exists := src[token]; exists {
			return val, true, nil
		}

		return "", false, fmt.Errorf("no such variable exists under `%s` values", prefix)
	}
}

// FuncSource resolves `<prefix>.<key>` by calling fn with the token
func FuncSource(prefix string, fn func(ctx context.Context, key string) (string, error)) Source {
	return func(ctx context.Context, key string) (string, bool, error) {
		pre, token, _ := strings.Cut(key, ".")

		if pre != prefix {
			return "", false, nil
		}

		val, err := fn(ctx, token)
		if err != nil {
			return "", false, fmt.Errorf("no such variable exists under `%s` values", prefix)
		}

		return val, true, nil
	}
}

// ResolveMap resolves every value in values with the given sources
func ResolveMap(ctx context.Context, values map[string]string, sources ...Source) (map[string]string, error) {
	if len(values) == 0 {
		return values, nil
	}

	out := make(map[string]string, len(values))
	for key, value := range values {
		resolved, err := ResolveString(ctx, value, sources...)
		if err != nil {
			return nil, fmt.Errorf("resolve %q: %w", key, err)
		}
		out[key] = resolved
	}

	return out, nil
}

// ResolveString replaces every recognized {{...}} placeholder using the first source
// that owns its key. Sources are checked in order; unresolved placeholders are
// left untouched
func ResolveString(ctx context.Context, input string, sources ...Source) (string, error) {
	var out strings.Builder
	last := 0

	for _, loc := range varRegex.FindAllStringSubmatchIndex(input, -1) {
		out.WriteString(input[last:loc[0]])

		// 2 and 3 store the location of the first capture group (the key)
		key := input[loc[2]:loc[3]]

		resolved := false
		for _, source := range sources {
			val, exists, err := source(ctx, key)
			if err != nil {
				return input, err
			}
			if exists {
				out.WriteString(val)
				resolved = true
				break
			}
		}

		if !resolved {
			out.WriteString(input[loc[0]:loc[1]])
		}

		last = loc[1]
	}

	out.WriteString(input[last:])

	return out.String(), nil
}
