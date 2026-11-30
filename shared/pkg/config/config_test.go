package config

import (
	"testing"
)

func TestStringDefault(t *testing.T) {
	t.Setenv("CFG_TEST_KEY_EMPTY", "")
	if got := String("CFG_TEST_KEY_EMPTY", "fallback"); got != "fallback" {
		t.Fatalf("空值应回退默认, got %q", got)
	}
}

func TestStringFromEnv(t *testing.T) {
	t.Setenv("CFG_TEST_KEY_SET", "hello")
	if got := String("CFG_TEST_KEY_SET", "fallback"); got != "hello" {
		t.Fatalf("应读取环境变量, got %q", got)
	}
}

func TestInt(t *testing.T) {
	t.Setenv("CFG_TEST_INT", "8080")
	if got := Int("CFG_TEST_INT", 9000); got != 8080 {
		t.Fatalf("got %d", got)
	}
	t.Setenv("CFG_TEST_INT_BAD", "not-a-number")
	if got := Int("CFG_TEST_INT_BAD", 9000); got != 9000 {
		t.Fatalf("解析失败应回退, got %d", got)
	}
}

func TestBool(t *testing.T) {
	t.Setenv("CFG_TEST_BOOL", "true")
	if !Bool("CFG_TEST_BOOL", false) {
		t.Fatal("应读取 true")
	}
	t.Setenv("CFG_TEST_BOOL_BAD", "maybe")
	if !Bool("CFG_TEST_BOOL_BAD", true) {
		t.Fatal("解析失败应回退 true")
	}
}
