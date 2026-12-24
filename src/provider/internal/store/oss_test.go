package store

// 对象存储驱动（生产路径）：用本地假服务模拟 OSS 的 GET / PUT 对象接口，
// 覆盖「写后读得回」「读失败要报错」「桶不存在要报错」三条，不必连真桶。

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"
)

const testBucket = "qtcloud-support-provider"

// fakeOSS 是只认单对象的极简 OSS：GET 取值、PUT 覆盖、DELETE 删除、GET?list-type=2 列举。
type fakeOSS struct {
	mu       sync.Mutex
	objects  map[string][]byte
	broken   bool // 服务端故障：一切请求 500
	noBucket bool // 桶不存在：一切请求 404 NoSuchBucket
}

// normKey 把请求路径规范成桶内对象键；SDK 对本地地址走 path-style（/桶/键）。
func normKey(p string) string {
	p = strings.TrimPrefix(p, "/")
	if p == testBucket {
		return ""
	}
	return strings.TrimPrefix(p, testBucket+"/")
}

func newFakeOSS(t *testing.T) (*fakeOSS, *httptest.Server) {
	t.Helper()
	f := &fakeOSS{objects: map[string][]byte{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "OSS ") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		f.mu.Lock()
		defer f.mu.Unlock()

		if f.broken {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if f.noBucket {
			writeOSSError(w, http.StatusNotFound, "NoSuchBucket")
			return
		}

		if r.Method == http.MethodGet && r.URL.Query().Get("list-type") == "2" {
			prefix := r.URL.Query().Get("prefix")
			var keys []string
			for k := range f.objects {
				if strings.HasPrefix(k, prefix) {
					keys = append(keys, k)
				}
			}
			sort.Strings(keys)
			var b strings.Builder
			b.WriteString(`<?xml version="1.0" encoding="UTF-8"?><ListBucketResult>`)
			b.WriteString(`<Name>` + testBucket + `</Name>`)
			b.WriteString(`<Prefix>` + url.QueryEscape(prefix) + `</Prefix>`)
			b.WriteString(`<MaxKeys>1000</MaxKeys><IsTruncated>false</IsTruncated>`)
			for _, k := range keys {
				b.WriteString(`<Contents><Key>` + url.QueryEscape(k) + `</Key><Size>` +
					fmt.Sprint(len(f.objects[k])) + `</Size>` +
					`<LastModified>2026-12-24T10:00:00.000Z</LastModified></Contents>`)
			}
			b.WriteString(`</ListBucketResult>`)
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, b.String())
			return
		}

		key := normKey(r.URL.Path)
		body, ok := f.objects[key]
		switch r.Method {
		case http.MethodHead:
			if !ok {
				// HEAD 不带响应体，与真实 OSS 一致。
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Length", fmt.Sprint(len(body)))
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			if !ok {
				writeOSSError(w, http.StatusNotFound, "NoSuchKey")
				return
			}
			_, _ = w.Write(body)
		case http.MethodPut:
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			f.objects[key] = raw
			w.WriteHeader(http.StatusOK)
		case http.MethodDelete:
			delete(f.objects, key)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	t.Cleanup(srv.Close)
	return f, srv
}

// get 读假服务里的落盘对象（持锁，断言落盘状态用）；兼容带桶名/不带桶名两种写法。
func (f *fakeOSS) get(key string) []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.objects[normKey(key)]
}

// writeOSSError 写 OSS 规范错误响应（XML + 状态码），SDK 解析成 ServiceError。
func writeOSSError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?>
<Error>
  <Code>`+code+`</Code>
  <Message>fake oss error</Message>
  <RequestId>fake-request</RequestId>
  <HostId>fake</HostId>
</Error>`)
}

// withFakeOSS 把 OSS 连接配置指向本地假服务，同时清掉 CONFIG_PATH 干扰。
func withFakeOSS(t *testing.T, srv *httptest.Server) {
	t.Helper()
	t.Setenv("CONFIG_PATH", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ENDPOINT", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ACCESS_KEY_ID", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ACCESS_KEY_SECRET", "")
	t.Setenv("QTCLOUD_OSS_ENDPOINT", srv.URL)
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_ID", "test-key")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_SECRET", "test-secret")
}

func newOSSStoreForTest(t *testing.T) (*ossStore, *fakeOSS, *httptest.Server) {
	t.Helper()
	fake, srv := newFakeOSS(t)
	withFakeOSS(t, srv)
	st, err := New(Config{Driver: "oss", Path: testBucket, Key: "support.json"})
	if err != nil {
		t.Fatalf("New(oss): %v", err)
	}
	return st.(*ossStore), fake, srv
}

// oss 驱动：对象不存在当空存储起步，写后读得回，落盘对象就是这份字节。
func TestOSSStoreRoundTrip(t *testing.T) {
	st, fake, _ := newOSSStoreForTest(t)

	if _, found, err := st.Load(); err != nil || found {
		t.Fatalf("对象不存在时该当空存储起步：found=%v err=%v", found, err)
	}

	payload := []byte(`{"items":[]}`)
	if err := st.Save(payload); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if got := fake.get(testBucket + "/support.json"); !bytes.Equal(got, payload) {
		t.Fatalf("落盘对象 = %q, want %q", got, payload)
	}

	again, err := New(Config{Driver: "oss", Path: testBucket, Key: "support.json"})
	if err != nil {
		t.Fatalf("重新打开: %v", err)
	}
	data, found, err := again.Load()
	if err != nil || !found {
		t.Fatalf("写后读回失败：found=%v err=%v", found, err)
	}
	if !bytes.Equal(data, payload) {
		t.Fatalf("读回字节 = %q, want %q", data, payload)
	}
}

// oss 驱动：读失败要报错，不吞成「空」。
func TestOSSStoreReportsReadFailure(t *testing.T) {
	st, fake, _ := newOSSStoreForTest(t)
	fake.broken = true

	if _, found, err := st.Load(); err == nil || found {
		t.Fatalf("读失败必须报错，不能当成空存储：found=%v err=%v", found, err)
	}
}

// oss 驱动：桶不存在是错误，不是空存储。
func TestOSSStoreReportsMissingBucket(t *testing.T) {
	st, fake, _ := newOSSStoreForTest(t)
	fake.noBucket = true

	if _, found, err := st.Load(); err == nil || found {
		t.Fatalf("桶不存在要报错：found=%v err=%v", found, err)
	}
}

// oss 驱动：凭证缺失时进程启动失败，不给空默认、不降级到 file。
func TestOSSStoreRejectsMissingCredentials(t *testing.T) {
	t.Setenv("CONFIG_PATH", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ENDPOINT", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ACCESS_KEY_ID", "")
	t.Setenv("QTCLOUD_SUPPORT_OSS_ACCESS_KEY_SECRET", "")
	t.Setenv("QTCLOUD_OSS_ENDPOINT", "oss-cn-hangzhou.aliyuncs.com")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_ID", "")
	t.Setenv("QTCLOUD_OSS_ACCESS_KEY_SECRET", "")

	if _, err := New(Config{Driver: "oss", Path: testBucket, Key: "support.json"}); err == nil {
		t.Fatal("凭证缺失必须启动失败")
	}
}

func TestOSSStoreRejectsMissingBucket(t *testing.T) {
	if _, err := New(Config{Driver: "oss", Key: "support.json"}); err == nil {
		t.Fatal("缺桶名必须启动失败")
	}
}
