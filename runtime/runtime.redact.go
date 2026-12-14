package runtime

import (
	"log/slog"
	"net/url"
	"slices"
	"strings"
)

const Redacted = "[redacted]"

var (
	secretKeys   = []string{"password", "token", "secret", "otp"}
	secretParams = []string{"code", "state"}
	urlKeys      = []string{"query", "referer", "referrer", "location", "x-original-uri", "x-original-url", "x-forwarded-uri", "x-rewrite-url"}
)

func namesSecret(key string) bool {
	key = strings.ToLower(key)
	for _, secret := range secretKeys {
		if strings.Contains(key, secret) {
			return true
		}
	}
	return false
}

func secretParam(name string) bool {
	if decoded, err := url.QueryUnescape(name); err == nil {
		name = decoded
	}
	return namesSecret(name) || slices.Contains(secretParams, strings.ToLower(name))
}

func redactQuery(query string) string {
	parts := strings.Split(query, "&")
	for i, part := range parts {
		if name, _, found := strings.Cut(part, "="); found && secretParam(name) {
			parts[i] = name + "=" + Redacted
		}
	}
	return strings.Join(parts, "&")
}

func redactURL(raw string) string {
	base, rest, found := strings.Cut(raw, "?")
	if !found {
		return raw
	}
	query, fragment, hasFragment := strings.Cut(rest, "#")
	redacted := base + "?" + redactQuery(query)
	if hasFragment {
		redacted += "#" + fragment
	}
	return redacted
}

func redactURLValue(key string, value slog.Value) (slog.Value, bool) {
	redact := redactURL
	if strings.EqualFold(key, "query") {
		redact = redactQuery
	}

	switch value.Kind() {
	case slog.KindString:
		return slog.StringValue(redact(value.String())), true
	case slog.KindAny:
		if values, ok := value.Any().([]string); ok {
			redacted := make([]string, len(values))
			for i, v := range values {
				redacted[i] = redact(v)
			}
			return slog.AnyValue(redacted), true
		}
	}
	return value, false
}

func redactSecrets(groups []string, attr slog.Attr) slog.Attr {
	if attr.Value.Kind() == slog.KindGroup {
		return attr
	}

	if namesSecret(attr.Key) || slices.ContainsFunc(groups, namesSecret) {
		return slog.String(attr.Key, Redacted)
	}

	if slices.ContainsFunc(urlKeys, func(k string) bool { return strings.EqualFold(k, attr.Key) }) {
		if value, ok := redactURLValue(attr.Key, attr.Value); ok {
			return slog.Attr{Key: attr.Key, Value: value}
		}
	}

	return attr
}

func handlerOptions(level slog.Leveler) *slog.HandlerOptions {
	return &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redactSecrets,
	}
}
