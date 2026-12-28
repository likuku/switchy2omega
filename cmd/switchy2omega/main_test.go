package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRun_单文件转换(t *testing.T) {
	root := filepath.Clean("../..")
	in := filepath.Join(root, "SwitchyOptions.bak")
	out := filepath.Join(t.TempDir(), "omega.bak")

	var stdout, stderr bytes.Buffer
	err := run([]string{"-in", in, "-out", out}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run 失败: %v, stderr=%s", err, stderr.String())
	}

	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("读取输出失败: %v", err)
	}
	if len(b) == 0 {
		t.Fatalf("输出为空")
	}
	if !bytes.Contains(b, []byte("\"schemaVersion\": 2")) {
		t.Fatalf("输出缺少 schemaVersion: %s", string(b[:200]))
	}
}

func TestRun_缺少参数(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{}, &stdout, &stderr)
	if err == nil {
		t.Fatalf("期望错误")
	}
}
