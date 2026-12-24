package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// defaultKey 是 Key 缺省时的对象名。
const defaultKey = "support.json"

// fileStore 把本地目录当作桶：对象键映射为目录下的相对路径。
//
// 只给本地开发与测试用：生产走 oss 驱动，容器里只有 /tmp 可写，
// 落本地文件等于实例回收即丢。
type fileStore struct {
	dir string
	key string // Load/Save 的单对象键
}

func newFileStore(dir, key string) (*fileStore, error) {
	if dir == "" {
		return nil, errors.New("file 驱动缺本地目录路径（QTCLOUD_SUPPORT_STORE_PATH）")
	}
	if key == "" {
		key = defaultKey
	}
	return &fileStore{dir: dir, key: key}, nil
}

// objectPath 把对象键映射成本地路径；拒绝空键与逃出目录的键。
func (s *fileStore) objectPath(key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", errors.New("对象键不能为空")
	}
	clean := path.Clean("/" + key)
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" || rel == "." {
		return "", fmt.Errorf("对象键不合法：%q", key)
	}
	return filepath.Join(s.dir, filepath.FromSlash(rel)), nil
}

// Load 读单对象；文件不存在当空存储起步，其余错误一律上报。
func (s *fileStore) Load() ([]byte, bool, error) {
	return s.Get(s.key)
}

// Save 单对象整份覆盖：先写同目录临时文件再改名，不落半截文件。
func (s *fileStore) Save(data []byte) error {
	return s.Put(s.key, data)
}

// Get 按对象键读；目录占位键（以 / 结尾）存在时返回 0 字节对象。
func (s *fileStore) Get(key string) ([]byte, bool, error) {
	if strings.HasSuffix(key, "/") {
		p, err := s.objectPath(strings.TrimSuffix(key, "/"))
		if err != nil {
			return nil, false, err
		}
		info, err := os.Stat(p)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		if err != nil {
			return nil, false, fmt.Errorf("读 %s 失败：%w", p, err)
		}
		if info.IsDir() {
			return []byte{}, true, nil
		}
		return nil, false, nil
	}
	p, err := s.objectPath(key)
	if err != nil {
		return nil, false, err
	}
	raw, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("读 %s 失败：%w", p, err)
	}
	return raw, true, nil
}

// Put 按对象键整对象覆盖：先写同目录临时文件再改名，不落半截文件。
func (s *fileStore) Put(key string, data []byte) error {
	if strings.TrimSpace(key) == "" {
		return errors.New("对象键不能为空")
	}
	if strings.HasSuffix(key, "/") {
		p, err := s.objectPath(strings.TrimSuffix(key, "/"))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(p, 0o700); err != nil {
			return fmt.Errorf("建目录失败：%w", err)
		}
		return nil
	}
	p, err := s.objectPath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return fmt.Errorf("建目录失败：%w", err)
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("写 %s 失败：%w", tmp, err)
	}
	if err := os.Rename(tmp, p); err != nil {
		return fmt.Errorf("落盘 %s 失败：%w", p, err)
	}
	return nil
}

// Delete 删除对象键；不存在视为成功（与 OSS DeleteObject 幂等一致）。
func (s *fileStore) Delete(key string) error {
	if strings.HasSuffix(key, "/") {
		p, err := s.objectPath(strings.TrimSuffix(key, "/"))
		if err != nil {
			return err
		}
		err = os.Remove(p)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("删除 %s 失败：%w", p, err)
		}
		return nil
	}
	p, err := s.objectPath(key)
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("删除 %s 失败：%w", p, err)
	}
	return nil
}

// List 列举以 prefix 开头的对象：本地目录按以 / 结尾的 0 字节对象上报，
// 但不报遍历起点自身（prefix 以 / 结尾时跳过 prefix 这个目录键），与 oss 对齐。
func (s *fileStore) List(prefix string) ([]Object, error) {
	var objs []Object
	err := filepath.WalkDir(s.dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, fs.ErrNotExist) && p == s.dir {
				return nil
			}
			return walkErr
		}
		if p == s.dir {
			return nil
		}
		rel, err := filepath.Rel(s.dir, p)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		var size int64
		if d.IsDir() {
			key += "/"
		} else {
			info, err := d.Info()
			if err != nil {
				return err
			}
			size = info.Size()
		}
		if !strings.HasPrefix(key, prefix) {
			return nil
		}
		// 不报遍历起点自身：prefix 以 / 结尾时，正是起点目录的那个键。
		if strings.HasSuffix(prefix, "/") && key == prefix {
			return nil
		}
		objs = append(objs, Object{Key: key, Size: size})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("列举 %s 失败：%w", prefix, err)
	}
	sort.Slice(objs, func(i, j int) bool { return objs[i].Key < objs[j].Key })
	return objs, nil
}
