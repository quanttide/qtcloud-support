// Package store 是支持云数据的持久化：整份读/写与按对象键读写、列举。
//
// 两个驱动：file 给本地开发与测试（Path 是本地目录，Key 是目录下的文件名），
// oss 给生产（Path 是桶名，Key 是对象键）。对象存储会失联，「读不到」不能伪装成
// 「空」：读与列举的错误一律上抛，由调用方决定是否让进程起不来。
//
// 多对象读写接口（Get/Put/Delete/List）的两个驱动行为同形：
//   - Get 用 found=false 表达「对象不存在」，其余错误一律 error；
//   - List 按对象键字典序返回，目录（以 / 结尾）按 0 字节对象上报，
//     不报遍历起点自身（与 OSS 目录占位对象对齐）。
package store

import "fmt"

// Config 是持久化配置：Driver 选驱动，Path 的含义随驱动变。
type Config struct {
	Driver string // file / oss，空值按 file
	Path   string // file: 本地目录；oss: 桶名
	Key    string // file: 目录下的文件名；oss: 对象键
}

// Object 是 List 返回的一个对象条目；目录以 / 结尾上报，Size 为 0。
type Object struct {
	Key  string
	Size int64
}

// Store 是持久化抽象：Load/Save 是单对象整份读写（小对象用），
// Get/Put/Delete/List 是多对象读写。
type Store interface {
	Load() (data []byte, found bool, err error)
	Save(data []byte) error

	// Get 按对象键读；found=false 表示对象不存在，其余错误一律上抛。
	Get(key string) (data []byte, found bool, err error)
	// Put 按对象键整对象覆盖写。
	Put(key string, data []byte) error
	// Delete 删除对象键；对象不存在视为成功（幂等）。
	Delete(key string) error
	// List 列举以 prefix 开头的对象，按对象键字典序返回。
	List(prefix string) ([]Object, error)
}

// New 按驱动分发；Driver 为空时用 file。
func New(cfg Config) (Store, error) {
	driver := cfg.Driver
	if driver == "" {
		driver = "file"
	}
	switch driver {
	case "file":
		return newFileStore(cfg.Path, cfg.Key)
	case "oss":
		return newOSSStore(cfg.Path, cfg.Key)
	default:
		return nil, fmt.Errorf("未知的 store 驱动：%s（可选 file / oss）", driver)
	}
}
