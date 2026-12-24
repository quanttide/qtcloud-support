package blueprint

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// 自报错误统一走 core toolkit 的 httpx.Nested 形状：
// {"error":{"code","message"}}（docs/api-references/provider.md 2.4）。

func badRequest(w http.ResponseWriter, message string) {
	httpx.WriteError(w, httpx.Nested, http.StatusBadRequest, "invalid_argument", message)
}

func notFound(w http.ResponseWriter, message string) {
	httpx.WriteError(w, httpx.Nested, http.StatusNotFound, "not_found", message)
}

func conflict(w http.ResponseWriter, message string) {
	httpx.WriteError(w, httpx.Nested, http.StatusConflict, "conflict", message)
}

func internalError(w http.ResponseWriter, message string) {
	httpx.WriteError(w, httpx.Nested, http.StatusInternalServerError, "internal_error", message)
}

// maxBodyBytes 限制请求体大小：数据面写的是小对象，不需要更大的体。
const maxBodyBytes = 1 << 20

// decodeJSON 读入请求体并按 dst 解析；非法 JSON 或空体返回 error 供调用方回 400。
func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("请求体为空")
	}
	limited := http.MaxBytesReader(nil, r.Body, maxBodyBytes)
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("请求体为空")
		}
		return err
	}
	return nil
}
