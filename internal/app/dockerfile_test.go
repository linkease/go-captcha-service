package app

import (
	"os"
	"strings"
	"testing"
)

func TestScratchImageUsesExecFormHealthcheck(t *testing.T) {
	contents, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	dockerfile := string(contents)
	if !strings.Contains(dockerfile, `CMD ["/app/go-captcha-service", "--health-check=true"]`) {
		t.Fatal("scratch image healthcheck must invoke the binary in exec form")
	}
	if strings.Contains(dockerfile, "|| exit 1") {
		t.Fatal("scratch image healthcheck must not require /bin/sh")
	}
}
