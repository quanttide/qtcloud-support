package api

import (
	"encoding/json"
	"net/http"
)

// WriteJSON 是成功响应的唯一出口：状态码 + JSON 体。
func WriteJSON(w http.ResponseWriter, v any, status int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError 是错误响应的唯一出口：{"error":{"code","message"}}，
// 调用方只按这一种形状解析错误。
func WriteError(w http.ResponseWriter, code string, message string, status int) {
	WriteJSON(w, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	}, status)
}
