package server

import (
	"archive/zip"
	"bytes"
	"net/http"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func buildPackZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}


func uploadPack(t *testing.T, s *Server, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "pack.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/skills/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rr := httptest.NewRecorder()
	s.fsUploadSkill(rr, req)
	return rr
}
const mdA = "---\nname: alpha\ndescription: first\n---\n\n# alpha\n"
const mdB = "---\nname: beta\ndescription: second\n---\n\n# beta\n"
const mdB2 = "---\nname: beta\ndescription: second-different\n---\n\n# beta v2\n"

// 一个压缩包里多个技能目录：全部装上，不是只装最浅那个。
func TestSkillZipPackInstallsEverySkill(t *testing.T) {
	dir := t.TempDir()
	s := &Server{skillDir: dir}
	data := buildPackZip(t, map[string]string{
		"pack/alpha/SKILL.md":   mdA,
		"pack/alpha/extra.md":   "extra",
		"pack/deep/beta/SKILL.md": mdB,
		"pack/deep/beta/run.py":   "print(1)",
		"pack/README.md":          "bundle readme",
	})
	rr := uploadPack(t, s, data)
	if rr.Code != 201 {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	for _, n := range []string{"alpha", "beta"} {
		if _, err := os.Stat(filepath.Join(dir, n, "SKILL.md")); err != nil {
			t.Fatalf("skill %q not installed: %v", n, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "alpha", "extra.md")); err != nil {
		t.Fatal("alpha side file missing")
	}
	// README.md 不属于任何技能，不应被塞进某个技能目录
	if _, err := os.Stat(filepath.Join(dir, "alpha", "README.md")); err == nil {
		t.Fatal("bundle README leaked into alpha")
	}
}

// 同名不同内容：自动加后缀，两者共存。
func TestSkillZipPackRenamesCollision(t *testing.T) {
	dir := t.TempDir()
	s := &Server{skillDir: dir}
	data := buildPackZip(t, map[string]string{
		"a/beta/SKILL.md": mdB,
		"b/beta/SKILL.md": mdB2,
	})
	rr := uploadPack(t, s, data)
	if rr.Code != 201 {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "beta", "SKILL.md")); err != nil {
		t.Fatal("first beta missing")
	}
	if _, err := os.Stat(filepath.Join(dir, "beta-2", "SKILL.md")); err != nil {
		t.Fatal("collision not renamed to beta-2")
	}
}

// 内层技能的文件不应被外层技能重复拷贝。
func TestSkillZipPackDoesNotDuplicateNestedFiles(t *testing.T) {
	dir := t.TempDir()
	s := &Server{skillDir: dir}
	data := buildPackZip(t, map[string]string{
		"outer/SKILL.md":            "---\nname: outer\ndescription: o\n---\n",
		"outer/inner/SKILL.md":      "---\nname: inner\ndescription: i\n---\n",
		"outer/inner/tool.sh":       "#!/bin/sh\n",
	})
	rr := uploadPack(t, s, data)
	if rr.Code != 201 {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "outer", "inner", "SKILL.md")); err == nil {
		t.Fatal("nested skill leaked into outer")
	}
	if _, err := os.Stat(filepath.Join(dir, "inner", "tool.sh")); err != nil {
		t.Fatal("inner skill lost its own files")
	}
}