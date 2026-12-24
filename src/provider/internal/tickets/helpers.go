package tickets

// 本包的响应与请求体小工具：一律转发到 quanttide-core-toolkit 的 httpx，
// 错误体固定 Nested 形状（见接口参考第 2.4 节）。

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// maxBodyBytes 限制请求体大小：数据面写的是小对象。
const maxBodyBytes = 1 << 20

func writeJSON(w http.ResponseWriter, v any, status int) { httpx.WriteJSON(w, status, v) }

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

func badGateway(w http.ResponseWriter, code, message string) {
	httpx.WriteError(w, httpx.Nested, http.StatusBadGateway, code, message)
}

// decodeJSON 读入请求体并解析；未知字段直接拒。
func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("请求体为空")
	}
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("请求体为空")
		}
		return err
	}
	return nil
}
