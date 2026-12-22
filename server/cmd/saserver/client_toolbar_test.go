package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// 右上角工具栏（辅助栏里的便捷传送 / 积分商城 / 仓库 + 职业技能树）依赖 compat 把
// FieldAssist 注入 main.js；任何客户端改动让 patch 锚点失配，整个辅助栏都不会出现。
// 这里从 client/src 现建一份客户端，经兼容层取 served main.js/assist.js，再在假 DOM 上
// 执行 mountTopButtons，确保按钮能挂上、能按野外/战斗正确显示。
func TestClientTopRightToolbarMounts(t *testing.T) {
	forEachClientEntry(t, func(t *testing.T, node, dir string) {
		files := os.DirFS(dir)
		handler := clientFieldCompatibility(http.FileServerFS(files), files)
		get := func(path string) string {
			t.Helper()
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
			if res.Code != http.StatusOK {
				t.Fatalf("GET %s: %d", path, res.Code)
			}
			return res.Body.String()
		}
		main := get("/dist/main.js")
		if !strings.Contains(main, "import { FieldAssist }") || !strings.Contains(main, "const assist = new FieldAssist") || !strings.Contains(main, "assist.character") {
			t.Fatal("FieldAssist 没有注入 main.js（辅助栏/右上角工具栏会消失），检查 client 兼容 patch 的锚点")
		}
		if !strings.Contains(get("/dist/assist.js"), `class: "sa-assist-bar"`) {
			t.Fatal("assist.js 没有创建 .sa-assist-bar")
		}
		cmd := exec.Command(node, "client_compat/toolbar.mjs")
		cmd.Stdin = strings.NewReader(main)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("toolbar harness: %v\n%s", err, out)
		}
	})
}
