package server

import (
	"context"
	"testing"

	"github.com/wenlng/go-captcha-service/proto"
)

func TestGRPCCaptchaRoundTrip(t *testing.T) {
	svcCtx := newServerContextForTest(t)
	server := NewGoCaptchaServer(svcCtx)

	created, err := server.GetData(context.Background(), &proto.GetDataRequest{Id: "click-default-ch"})
	if err != nil {
		t.Fatal(err)
	}
	if created.CaptchaKey == "" || created.Id != "click-default-ch" {
		t.Fatalf("unexpected response: %+v", created)
	}

	checked, err := server.CheckData(context.Background(), &proto.CheckDataRequest{
		Id: "click-default-ch", CaptchaKey: created.CaptchaKey,
		Value: answerForServerCaptcha(t, svcCtx, created.CaptchaKey),
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked.Data != "ok" {
		t.Fatalf("correct answer was rejected: %+v", checked)
	}
}

func TestGRPCGetDataValidatesID(t *testing.T) {
	server := NewGoCaptchaServer(newServerContextForTest(t))
	missing, err := server.GetData(context.Background(), &proto.GetDataRequest{})
	if err != nil || missing.Message != "missing id parameter" {
		t.Fatalf("unexpected missing-id response: %+v, %v", missing, err)
	}
	unknown, err := server.GetData(context.Background(), &proto.GetDataRequest{Id: "does-not-exist"})
	if err != nil || unknown.Message != "captcha type not found" {
		t.Fatalf("unexpected unknown-id response: %+v, %v", unknown, err)
	}
}
