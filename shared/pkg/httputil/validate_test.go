package httputil

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type bindReq struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}

func TestBindJSONOK(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"张三","email":"a@b.com"}`))
	w := httptest.NewRecorder()
	var req bindReq
	if !BindJSON(w, r, &req) {
		t.Fatalf("应通过, body=%s", w.Body.String())
	}
	if req.Name != "张三" || req.Email != "a@b.com" {
		t.Fatalf("解析错误: %+v", req)
	}
}

func TestBindJSONInvalidBody(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{bad`))
	w := httptest.NewRecorder()
	var req bindReq
	if BindJSON(w, r, &req) {
		t.Fatal("非法 JSON 应失败")
	}
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "invalid body") {
		t.Fatalf("body=%s", w.Body.String())
	}
}

func TestBindJSONValidation(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"a","email":"not-email"}`))
	w := httptest.NewRecorder()
	var req bindReq
	if BindJSON(w, r, &req) {
		t.Fatal("校验应失败")
	}
	body := w.Body.String()
	if !strings.Contains(body, "长度不足") || !strings.Contains(body, "邮箱格式错误") {
		t.Fatalf("错误提示不完整: %s", body)
	}
}

func TestBindJSONMap(t *testing.T) {
	r := httptest.NewRequest(http.MethodPut, "/", strings.NewReader(`{"avatar":"https://x/a.png"}`))
	w := httptest.NewRecorder()
	var body map[string]interface{}
	if !BindJSON(w, r, &body) {
		t.Fatalf("map 应跳过 struct 校验, body=%s", w.Body.String())
	}
	if body["avatar"] != "https://x/a.png" {
		t.Fatalf("解析错误: %+v", body)
	}
}

func TestWriteBizError(t *testing.T) {
	w := httptest.NewRecorder()
	WriteBizError(w, 404, "not found")
	if w.Code != http.StatusOK {
		t.Fatalf("业务错误应保持 HTTP 200, got %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, `"code":404`) || !strings.Contains(body, `"message":"not found"`) || !strings.Contains(body, `"data":null`) {
		t.Fatalf("扁平错误格式错误: %s", body)
	}
}

func TestWriteErrorWithData(t *testing.T) {
	w := httptest.NewRecorder()
	WriteErrorWithData(w, http.StatusBadRequest, "最多投 2 个币", map[string]int{"my_coin": 2})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("got %d", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, `"my_coin":2`) || !strings.Contains(body, `"code":400`) {
		t.Fatalf("body=%s", body)
	}
}
