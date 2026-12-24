package store

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"

	"github.com/quanttide/qtcloud-support-provider/internal/config"
)

// ossStore 把对象存储桶当作持久化基座；Load/Save 是单对象读写，
// Get/Put/Delete/List 按对象键操作。
//
// 判存在直接 GET，不用 HEAD：HEAD 只回状态码，404 分不出 NoSuchKey
// （对象没有，当空存储起步）与 NoSuchBucket（桶没有，是错误）。
type ossStore struct {
	bucket *oss.Bucket
	key    string
}

// newOSSStore 建对象存储驱动。桶名与凭证缺一项都直接报错，进程起不来，
// 不给空默认、不静默降级到 file。
func newOSSStore(bucketName, key string) (*ossStore, error) {
	if bucketName == "" {
		return nil, errors.New("oss 驱动缺桶名（QTCLOUD_SUPPORT_STORE_PATH）")
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	if cfg.OSSEndpoint == "" || cfg.OSSAccessKeyID == "" || cfg.OSSAccessKeySecret == "" {
		return nil, errors.New("oss 驱动缺连接信息" +
			"（QTCLOUD_OSS_ENDPOINT / QTCLOUD_OSS_ACCESS_KEY_ID / QTCLOUD_OSS_ACCESS_KEY_SECRET " +
			"或 QTCLOUD_SUPPORT_OSS_* 同名项），拒绝启动")
	}
	if key == "" {
		key = defaultKey
	}
	client, err := oss.New(cfg.OSSEndpoint, cfg.OSSAccessKeyID, cfg.OSSAccessKeySecret)
	if err != nil {
		return nil, fmt.Errorf("初始化 OSS 调用端失败：%w", err)
	}
	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return nil, fmt.Errorf("打开 OSS 桶 %s 失败：%w", bucketName, err)
	}
	return &ossStore{bucket: bucket, key: key}, nil
}

// Load 读单对象：对象不存在当空存储起步，其余错误（鉴权、网络、桶不存在）上报。
func (s *ossStore) Load() ([]byte, bool, error) {
	return s.Get(s.key)
}

// Save 单对象整对象覆盖写。
func (s *ossStore) Save(data []byte) error {
	return s.Put(s.key, data)
}

// Get 按对象键读；NoSuchKey 当对象不存在，其余错误上报。
func (s *ossStore) Get(key string) ([]byte, bool, error) {
	body, err := s.bucket.GetObject(key)
	if err == nil {
		defer body.Close()
		raw, err := io.ReadAll(body)
		if err != nil {
			return nil, false, fmt.Errorf("读取对象 %s 失败：%w", key, err)
		}
		return raw, true, nil
	}
	var svcErr oss.ServiceError
	if errors.As(err, &svcErr) && svcErr.StatusCode == http.StatusNotFound && svcErr.Code == "NoSuchKey" {
		return nil, false, nil
	}
	return nil, false, fmt.Errorf("读取对象 %s 失败：%w", key, err)
}

// Put 按对象键整对象覆盖写。
func (s *ossStore) Put(key string, data []byte) error {
	if err := s.bucket.PutObject(key, bytes.NewReader(data)); err != nil {
		return fmt.Errorf("写入对象 %s 失败：%w", key, err)
	}
	return nil
}

// Delete 删除对象键；OSS DeleteObject 对不存在的对象同样返回成功（幂等）。
func (s *ossStore) Delete(key string) error {
	if err := s.bucket.DeleteObject(key); err != nil {
		return fmt.Errorf("删除对象 %s 失败：%w", key, err)
	}
	return nil
}

// List 列举以 prefix 开头的对象，按对象键字典序返回。
func (s *ossStore) List(prefix string) ([]Object, error) {
	var objs []Object
	token := ""
	for {
		opts := []oss.Option{oss.Prefix(prefix), oss.MaxKeys(1000)}
		if token != "" {
			opts = append(opts, oss.ContinuationToken(token))
		}
		res, err := s.bucket.ListObjectsV2(opts...)
		if err != nil {
			return nil, fmt.Errorf("列举 %s 失败：%w", prefix, err)
		}
		for _, o := range res.Objects {
			// 与 file 驱动对齐：不报遍历起点自身（prefix 以 / 结尾时的那个目录键）。
			if strings.HasSuffix(prefix, "/") && o.Key == prefix {
				continue
			}
			objs = append(objs, Object{Key: o.Key, Size: o.Size})
		}
		if !res.IsTruncated || res.NextContinuationToken == "" {
			break
		}
		token = res.NextContinuationToken
	}
	sort.Slice(objs, func(i, j int) bool { return objs[i].Key < objs[j].Key })
	return objs, nil
}
