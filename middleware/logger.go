package middleware

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

const RouteTagKey = "route_tag"

func RouteTag(tag string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(RouteTagKey, tag)
		c.Next()
	}
}

func SetUpLogger(server *gin.Engine) {
	server.Use(redactTaskArtifactAccessQuery())
	server.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		var requestID string
		if param.Keys != nil {
			requestID, _ = param.Keys[common.RequestIdKey].(string)
		}
		tag, _ := param.Keys[RouteTagKey].(string)
		if tag == "" {
			tag = "web"
		}
		path := param.Path
		// OAuth callbacks carry one-time codes and state in the query string.
		// Redact the log value only; the handler still needs the original query.
		if strings.HasPrefix(path, "/api/oauth/") || strings.HasPrefix(path, "/oauth/") {
			path, _, _ = strings.Cut(path, "?")
		}
		// A credential in the query string lands in this line, in the container
		// log and in the reverse proxy's access log, all of which are read by more
		// people than the key's owner. Gemini-compatible clients pass the API key as
		// `?key=`, so this is a normal path rather than a misuse. Mask the value and
		// keep the name, which is what makes the line still useful in a trace.
		path = redactSecretQueryParams(path)
		return fmt.Sprintf("[GIN] %s | %s | %s | %3d | %13v | %15s | %7s %s\n",
			param.TimeStamp.Format("2006/01/02 - 15:04:05"),
			tag,
			requestID,
			param.StatusCode,
			param.Latency,
			param.ClientIP,
			param.Method,
			path,
		)
	}))
}

// secretQueryParams are parameter names whose value is a credential.
//
// Matched case-insensitively on the decoded name. The list covers the names this
// project and the protocols it speaks actually use; `sig` is included because the
// task-artifact and Midjourney URLs carry a signature there.
var secretQueryParams = map[string]struct{}{
	"key":          {},
	"api_key":      {},
	"apikey":       {},
	"token":        {},
	"access_token": {},
	"sess":         {},
	"secret":       {},
	"signature":    {},
	"sig":          {},
	"password":     {},
}

// redactSecretQueryParams replaces the value of any credential parameter in a
// request target with a fixed mask.
//
// The query is rebuilt rather than cut off so the remaining parameters still show
// up in the line: dropping everything after the secret made a request with a
// filter look like a request without one. A malformed pair is passed through
// untouched — this must never be the reason a line disappears.
func redactSecretQueryParams(target string) string {
	path, query, found := strings.Cut(target, "?")
	if !found || query == "" {
		return target
	}

	kept := make([]string, 0, 4)
	for part := range strings.SplitSeq(query, "&") {
		rawName, _, hasValue := strings.Cut(part, "=")
		name, err := url.QueryUnescape(rawName)
		if err != nil {
			kept = append(kept, part)
			continue
		}
		if _, secret := secretQueryParams[strings.ToLower(strings.TrimSpace(name))]; !secret {
			kept = append(kept, part)
			continue
		}
		if !hasValue {
			kept = append(kept, part)
			continue
		}
		kept = append(kept, rawName+"=***")
	}
	if len(kept) == 0 {
		return path
	}
	return path + "?" + strings.Join(kept, "&")
}
