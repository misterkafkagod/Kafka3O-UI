package server

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// reactRoutes lists every React route and who serves it. When a page is ported in M27+, its entry changes to
// "go". The Cognito return path is handled by main.tsx, not the router.
var reactRoutes = map[string]string{
	"/":                                                    "react",
	"/administration":                                      "react",
	"/auth/cognito/callback":                               "react",
	"/clusters/:gatewayId":                                 "react",
	"/clusters/:gatewayId/brokers":                         "react",
	"/clusters/:gatewayId/topics":                          "react",
	"/clusters/:gatewayId/metrics":                         "react",
	"/clusters/:gatewayId/backups":                         "react",
	"/clusters/:gatewayId/connect":                         "react",
	"/clusters/:gatewayId/consumer-groups":                 "react",
	"/clusters/:gatewayId/consumer-groups/:groupId":        "react",
	"/clusters/:gatewayId/configuration":                   "react",
	"/clusters/:gatewayId/topics/:topicName":               "react",
	"/clusters/:gatewayId/topics/:topicName/messages":      "react",
	"/clusters/:gatewayId/topics/:topicName/consumers":     "react",
	"/clusters/:gatewayId/topics/:topicName/configuration": "react",
	"/clusters/:gatewayId/topics/:topicName/backup":        "react",
}

var routePath = regexp.MustCompile(`path="([^"]+)"`)

func TestEveryReactRouteIsListed(t *testing.T) {
	source, err := os.ReadFile("../../src/App.tsx")
	if err != nil {
		t.Fatal(err)
	}
	var unlisted []string
	for _, match := range routePath.FindAllStringSubmatch(string(source), -1) {
		if _, listed := reactRoutes[match[1]]; !listed {
			unlisted = append(unlisted, match[1])
		}
	}
	sort.Strings(unlisted)
	if len(unlisted) > 0 {
		t.Fatalf("React routes missing from reactRoutes: %v", unlisted)
	}
}

func TestEveryReactRouteIsServedWithTheSecurityHeaders(t *testing.T) {
	chain, _, _ := wholeConsoleServer(t)
	sample := strings.NewReplacer(":gatewayId", "kafka-a", ":groupId", "orders-app", ":topicName", "orders")
	for pattern, servedBy := range reactRoutes {
		if servedBy != "react" {
			continue
		}
		path := sample.Replace(pattern)
		response := send(chain, "GET", path+"?partition=0&offset=5", "localhost:5173", "")
		if response.Code != 200 || response.Body.String() != reactIndex || response.Header().Get("Content-Security-Policy") == "" ||
			response.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s = %d %q", path, response.Code, response.Body.String())
		}
	}
}
