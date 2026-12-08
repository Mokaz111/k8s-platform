package errcode

import "testing"

func TestOKIsTheOnlySuccessCode(t *testing.T) {
	if OK != 1 {
		t.Fatalf("OK = %d, want 1", OK)
	}
	if OK.HTTPStatus() != 200 {
		t.Fatalf("OK HTTP status = %d, want 200", OK.HTTPStatus())
	}
	if OK.Msg() != "OK" {
		t.Fatalf("OK message = %q, want OK", OK.Msg())
	}
}
