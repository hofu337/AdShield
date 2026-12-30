package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
)

// Keep operation names closed. Never copy request paths, bodies, bearer
// credentials or raw client addresses into the audit trail.
func mutation(op string) bool {
	switch op {
	case "login", "logout", "password", "settings", "restore", "rollback", "rule", "subscription", "model", "restart", "pause", "observe", "clearLogs", "software", "clientRules", "bypass", "reload", "diagnostics":
		return true
	}
	return false
}

type auditResponse struct {
	http.ResponseWriter
	code int
}

func (r *auditResponse) WriteHeader(status int) {
	r.code = status
	r.ResponseWriter.WriteHeader(status)
}

func (a *app) audit(op, ip string, code int) {
	if code == 0 {
		code = http.StatusInternalServerError
	}
	key := hmac.New(sha256.New, a.key)
	key.Write([]byte("console/audit/" + ip))
	a.e.Log("audit", fmt.Sprintf("%s HTTP %d #%x", op, code, key.Sum(nil)[:6]))
}

func auditOperation(op string, b []byte) string {
	switch op {
	case "software", "clientRules", "bypass", "subscription", "model", "observe":
		var req struct{ Action string }
		if json.Unmarshal(b, &req) != nil {
			return op
		}
		if op == "software" && req.Action == "status" || (op == "clientRules" || op == "bypass") && req.Action == "list" {
			return ""
		}
		switch req.Action {
		case "install", "auto", "check", "start", "stop", "save", "rollback", "update", "delete", "add", "edit", "remove", "set", "toggle":
			return op + "." + req.Action
		}
	}
	return op
}
