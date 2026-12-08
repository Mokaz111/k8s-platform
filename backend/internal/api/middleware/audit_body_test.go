package middleware

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/k8s-platform/console/internal/models"
)

func TestMaskAndTruncateBody_KubeconfigText(t *testing.T) {
	secret := "apiVersion: v1\r\nclusters:\r\n- cluster:\r\n    certificate-authority-data: " + strings.Repeat("A", 8000) + "\r\n"
	body, err := json.Marshal(map[string]string{
		"kubeconfig_text": secret,
		"name":            "prod",
	})
	if err != nil {
		t.Fatal(err)
	}

	out := maskAndTruncateBody("application/json", body, 4096)
	if !json.Valid(out) {
		t.Fatalf("audit body is not valid json: %s", out)
	}
	if bytes.Contains(out, []byte("certificate-authority-data")) || bytes.Contains(out, []byte("apiVersion")) {
		t.Fatalf("kubeconfig leaked into audit body: %s", out)
	}

	var obj map[string]any
	if err := json.Unmarshal(out, &obj); err != nil {
		t.Fatal(err)
	}
	if obj["kubeconfig_text"] != "***" {
		t.Fatalf("kubeconfig_text=%#v, want ***", obj["kubeconfig_text"])
	}
	if obj["name"] != "prod" {
		t.Fatalf("name=%#v, want prod", obj["name"])
	}
	if _, err := json.Marshal(models.JSONB(out)); err != nil {
		t.Fatalf("JSONB marshal: %v", err)
	}
}

func TestMaskAndTruncateBody_KubeconfigBase64(t *testing.T) {
	body := []byte(`{"kubeconfig_base64":"YXbpdmVyc2lvbjo=","code":"c1"}`)
	out := maskAndTruncateBody("application/json", body, 4096)
	var obj map[string]any
	if err := json.Unmarshal(out, &obj); err != nil {
		t.Fatalf("unmarshal: %v body=%s", err, out)
	}
	if obj["kubeconfig_base64"] != "***" {
		t.Fatalf("kubeconfig_base64=%#v, want ***", obj["kubeconfig_base64"])
	}
	if obj["code"] != "c1" {
		t.Fatalf("code=%#v", obj["code"])
	}
}

func TestMaskAndTruncateBody_OversizedJSONStaysValid(t *testing.T) {
	body, err := json.Marshal(map[string]string{
		"description": strings.Repeat("汉", 3000),
	})
	if err != nil {
		t.Fatal(err)
	}
	const maxBytes = 128
	out := maskAndTruncateBody("application/json", body, maxBytes)
	if !json.Valid(out) {
		t.Fatalf("truncated body is not valid json: %s", out)
	}
	if len(out) > maxBytes && string(out) != `{"_truncated":true}` {
		t.Fatalf("len=%d exceeds %d: %s", len(out), maxBytes, out)
	}
	var obj map[string]any
	if err := json.Unmarshal(out, &obj); err != nil {
		t.Fatal(err)
	}
	if obj["_truncated"] != true {
		t.Fatalf("expected truncated document, got %s", out)
	}
	if _, err := json.Marshal(models.JSONB(out)); err != nil {
		t.Fatalf("JSONB marshal of truncated body: %v", err)
	}
}

func TestMaskAndTruncateBody_SmallBodyPreserved(t *testing.T) {
	body := []byte(`{"name":"prod","description":"ok"}`)
	out := maskAndTruncateBody("application/json", body, 4096)
	var got, want map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &want); err != nil {
		t.Fatal(err)
	}
	if got["name"] != want["name"] || got["description"] != want["description"] {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if _, ok := got["_truncated"]; ok {
		t.Fatalf("small body should not be truncated: %s", out)
	}
}

func TestMaskAndTruncateBody_PasswordStillMasked(t *testing.T) {
	body := []byte(`{"password":"s3cret","username":"alice"}`)
	out := maskAndTruncateBody("application/json", body, 4096)
	var obj map[string]any
	if err := json.Unmarshal(out, &obj); err != nil {
		t.Fatal(err)
	}
	if obj["password"] != "***" || obj["username"] != "alice" {
		t.Fatalf("got %#v", obj)
	}
}

func TestMaskAndTruncateBody_Base64KubeconfigValue(t *testing.T) {
	// 字段名不含 kubeconfig，但内容是 kubeconfig（证书以 base64 出现，没有 PEM 头）
	kc := "apiVersion: v1\nclusters:\n- cluster:\n    certificate-authority-data: AAAA\n"
	body, err := json.Marshal(map[string]string{"manifest": kc, "note": "keep"})
	if err != nil {
		t.Fatal(err)
	}
	out := maskAndTruncateBody("application/json", body, 4096)
	var obj map[string]any
	if err := json.Unmarshal(out, &obj); err != nil {
		t.Fatal(err)
	}
	if obj["manifest"] != "***" {
		t.Fatalf("manifest=%#v, want ***", obj["manifest"])
	}
	if obj["note"] != "keep" {
		t.Fatalf("note=%#v", obj["note"])
	}
}
