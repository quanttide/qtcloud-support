package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// file 驱动：写后读得回，落盘状态与写入字节一致。
func TestFileStoreRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")

	st, err := New(Config{Driver: "file", Path: dir, Key: "support.json"})
	if err != nil {
		t.Fatalf("New(file): %v", err)
	}
	if _, found, err := st.Load(); err != nil || found {
		t.Fatalf("文件还没有时该当空存储起步：found=%v err=%v", found, err)
	}

	payload := []byte(`{"items":[]}`)
	if err := st.Save(payload); err != nil {
		t.Fatalf("Save: %v", err)
	}

	onDisk, err := os.ReadFile(filepath.Join(dir, "support.json"))
	if err != nil {
		t.Fatalf("读落盘文件: %v", err)
	}
	if !bytes.Equal(onDisk, payload) {
		t.Fatalf("落盘字节 = %q, want %q", onDisk, payload)
	}

	again, err := New(Config{Driver: "file", Path: dir, Key: "support.json"})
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

// Driver 为空按 file 处理；Key 为空回落到默认对象名。
func TestNewDefaultsToFileDriver(t *testing.T) {
	dir := t.TempDir()
	st, err := New(Config{Path: dir})
	if err != nil {
		t.Fatalf("New(空驱动): %v", err)
	}
	if err := st.Save([]byte(`{}`)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, defaultKey)); err != nil {
		t.Fatalf("默认对象名文件不存在：%v", err)
	}
}

// file 驱动：读失败要报错，不吞成空存储。
func TestFileStoreReportsReadFailure(t *testing.T) {
	dir := t.TempDir()
	// 在目标路径放一个同名目录：os.ReadFile 会报错，不能当成「对象不存在」。
	if err := os.MkdirAll(filepath.Join(dir, "support.json"), 0o700); err != nil {
		t.Fatal(err)
	}

	st, err := New(Config{Driver: "file", Path: dir, Key: "support.json"})
	if err != nil {
		t.Fatalf("New(file): %v", err)
	}
	if _, found, err := st.Load(); err == nil || found {
		t.Fatalf("读失败必须报错，不能当成空存储：found=%v err=%v", found, err)
	}
}

func TestNewRejectsUnknownDriver(t *testing.T) {
	if _, err := New(Config{Driver: "memory", Path: t.TempDir()}); err == nil {
		t.Fatal("未知驱动要报错")
	}
}

func TestNewRejectsMissingFileDir(t *testing.T) {
	if _, err := New(Config{Driver: "file"}); err == nil {
		t.Fatal("file 驱动缺目录必须报错")
	}
}
