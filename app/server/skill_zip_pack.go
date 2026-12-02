package server

// 多技能包安装：ARTEX 原来的 zip 上传只认「最浅的那一个 SKILL.md」，一个压缩包只能装进
// 一个技能。技能合集（workbuddy / codex / 各种 bundle）都是「压缩包里套一堆技能目录」，
// 于是拖进去只会装上其中一个，其余静默丢弃。
//
// 这里补上多技能路径：把压缩包里每一个含 SKILL.md 的目录都当成一个独立技能逐个安装，
// 遇到同名（已存在或本包内重复）自动加 -2 / -3 后缀，overwrite=true 时才覆盖第一个同名
// 目标。单技能压缩包仍然走原来的 fsUploadSkill 逻辑，行为不变。

import (
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// skillZipRoot 是压缩包内的一个技能根：prefix 为空表示 SKILL.md 就在压缩包根上。
type skillZipRoot struct {
	prefix string
	entry  *skillZipEntry
}

// skillZipRoots 找出压缩包里所有的技能根，按深度升序（外层先装）。
// 嵌套在别的技能目录里的 SKILL.md 也算独立技能——技能合集就是这么组织的。
func skillZipRoots(entries []skillZipEntry) []skillZipRoot {
	var roots []skillZipRoot
	for i := range entries {
		e := &entries[i]
		if path.Base(e.name) != "SKILL.md" {
			continue
		}
		dir := path.Dir(e.name)
		prefix := ""
		if dir != "." {
			prefix = dir + "/"
		}
		roots = append(roots, skillZipRoot{prefix: prefix, entry: e})
	}
	sort.SliceStable(roots, func(i, j int) bool {
		di := strings.Count(roots[i].prefix, "/")
		dj := strings.Count(roots[j].prefix, "/")
		if di != dj {
			return di < dj
		}
		return roots[i].prefix < roots[j].prefix
	})
	return roots
}

// belongsToRoot 判断条目是否属于该技能根，并且不属于任何更深的技能根
// （否则外层技能会把内层技能的文件也拷一份，体积和内容都会重复）。
func belongsToRoot(name string, prefix string, all []skillZipRoot, self int) bool {
	if prefix != "" {
		if !strings.HasPrefix(name, prefix) {
			return false
		}
	}
	rel := strings.TrimPrefix(name, prefix)
	if rel == "" {
		return false
	}
	for i, r := range all {
		if i == self || r.prefix == "" {
			continue
		}
		if strings.HasPrefix(r.prefix, prefix) && strings.HasPrefix(name, r.prefix) {
			return false
		}
	}
	return true
}

// sanitizeSkillName 把任意字符串收成 validSkillName 能接受的形状：
// 小写、只留字母/数字/连字符/中文等非 ASCII 字母、无连续 --、首字符是字母、≤64。
func sanitizeSkillName(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(raw) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-':
			if r == '-' {
				if prevDash || b.Len() == 0 {
					continue
				}
				prevDash = true
			} else {
				prevDash = false
			}
			b.WriteRune(r)
		case r > unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			prevDash = false
			b.WriteRune(r)
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return ""
	}
	rs := []rune(out)
	if len(rs) > 64 {
		rs = rs[:64]
		out = strings.Trim(string(rs), "-")
	}
	if out == "" {
		return ""
	}
	first, _ := utf8.DecodeRuneInString(out)
	if !((first >= 'a' && first <= 'z') || (first > unicode.MaxASCII && unicode.IsLetter(first))) {
		out = "skill-" + out
		if len([]rune(out)) > 64 {
			out = string([]rune(out)[:64])
		}
		out = strings.Trim(out, "-")
	}
	if !validSkillName(out) {
		return ""
	}
	return out
}

// installSkillZipPack 逐个安装压缩包里的全部技能，返回已装与跳过的清单。
func (s *Server) installSkillZipPack(w http.ResponseWriter, r *http.Request, entries []skillZipEntry, roots []skillZipRoot) {
	overwrite := r.URL.Query().Get("overwrite") == "true"
	_ = os.MkdirAll(s.skillDir, 0o755)

	used := map[string]bool{}
	if existing, err := os.ReadDir(s.skillDir); err == nil {
		for _, e := range existing {
			if e.IsDir() {
				used[strings.ToLower(e.Name())] = true
			}
		}
	}

	installed := make([]map[string]any, 0, len(roots))
	skipped := make([]map[string]any, 0)

	for idx, root := range roots {
		md, err := readZipEntry(root.entry.f)
		if err != nil {
			skipped = append(skipped, map[string]any{"prefix": root.prefix, "reason": "读取 SKILL.md 失败：" + err.Error()})
			continue
		}
		name := skillNameFromFrontmatter(md)
		if !validSkillName(name) {
			fallback := ""
			if root.prefix != "" {
				fallback = path.Base(strings.TrimSuffix(root.prefix, "/"))
			}
			name = sanitizeSkillName(fallback)
		}
		if !validSkillName(name) {
			skipped = append(skipped, map[string]any{"prefix": root.prefix, "reason": "无法确定合法的 skill 名称"})
			continue
		}

		target := name
		overwriting := false
		if used[strings.ToLower(target)] {
			if overwrite {
				overwriting = true
			} else {
				for n := 2; n < 1000; n++ {
					cand := name + "-" + strconv.Itoa(n)
					if !used[strings.ToLower(cand)] {
						target = cand
						break
					}
				}
			}
		}

		skillPath := filepath.Join(s.skillDir, target)
		tmp, terr := os.MkdirTemp(s.skillDir, ".upload-*")
		if terr != nil {
			skipped = append(skipped, map[string]any{"prefix": root.prefix, "reason": terr.Error()})
			continue
		}

		var total int64
		files := 0
		failed := ""
		for _, e := range entries {
			if !belongsToRoot(e.name, root.prefix, roots, idx) {
				continue
			}
			rel := strings.TrimPrefix(e.name, root.prefix)
			clean, msg := skillRelPath(rel)
			if msg != "" {
				failed = "非法路径 " + e.name + "：" + msg
				break
			}
			if files++; files > maxSkillEntries {
				failed = "文件过多"
				break
			}
			if e.f.UncompressedSize64 > maxSkillFileBytes {
				failed = "文件过大：" + rel
				break
			}
			dst := filepath.Join(tmp, clean)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				failed = err.Error()
				break
			}
			rc, oerr := e.f.Open()
			if oerr != nil {
				failed = oerr.Error()
				break
			}
			out, cerr := os.Create(dst)
			if cerr != nil {
				rc.Close()
				failed = cerr.Error()
				break
			}
			n, cpErr := io.Copy(out, io.LimitReader(rc, maxSkillFileBytes+1))
			out.Close()
			rc.Close()
			if cpErr != nil {
				failed = cpErr.Error()
				break
			}
			total += n
			if total > maxSkillTotalBytes {
				failed = "解压后过大"
				break
			}
		}
		if failed != "" {
			os.RemoveAll(tmp)
			skipped = append(skipped, map[string]any{"prefix": root.prefix, "name": target, "reason": failed})
			continue
		}
		if _, err := os.Stat(filepath.Join(tmp, "SKILL.md")); err != nil {
			os.RemoveAll(tmp)
			skipped = append(skipped, map[string]any{"prefix": root.prefix, "name": target, "reason": "缺少 SKILL.md"})
			continue
		}
		if overwriting {
			_ = os.RemoveAll(skillPath)
		}
		if err := os.Rename(tmp, skillPath); err != nil {
			os.RemoveAll(tmp)
			skipped = append(skipped, map[string]any{"prefix": root.prefix, "name": target, "reason": "安装失败：" + err.Error()})
			continue
		}
		used[strings.ToLower(target)] = true
		installed = append(installed, map[string]any{"name": target, "files": files, "overwritten": overwriting})
	}

	writeJSON(w, 201, map[string]any{
		"installed": installed,
		"skipped":   skipped,
		"count":     len(installed),
	})
}