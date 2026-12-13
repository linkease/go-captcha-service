package server

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wenlng/go-captcha-service/internal/cache"
	"github.com/wenlng/go-captcha-service/internal/common"
	"github.com/wenlng/go-captcha-service/internal/config"
	"github.com/wenlng/go-captcha-service/internal/pkg/gocaptcha"
	gocaptchaconfig "github.com/wenlng/go-captcha-service/internal/pkg/gocaptcha/config"
	"github.com/wenlng/go-captcha/v2/click"
	"github.com/wenlng/go-captcha/v2/slide"
	"go.uber.org/zap"
)

func newServerContextForTest(t *testing.T) *common.SvcContext {
	t.Helper()
	cacheMgr, err := cache.NewCacheManager(&cache.CacheMgrParams{
		Type: cache.CacheTypeMemory, KeyPrefix: "TEST_CAPTCHA_DATA:",
		Ttl: time.Minute, CleanInt: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cacheMgr.Close() })
	captcha, err := gocaptcha.Setup(&gocaptchaconfig.DynamicCaptchaConfig{Config: gocaptchaconfig.DefaultConfig()})
	if err != nil {
		t.Fatal(err)
	}
	return &common.SvcContext{
		CacheMgr: cacheMgr, DynamicConfig: config.DefaultDynamicConfig(),
		Logger: zap.NewNop(), Captcha: captcha,
	}
}

func answerForServerSlideCaptcha(t *testing.T, svcCtx *common.SvcContext, key string) string {
	t.Helper()
	raw, err := svcCtx.CacheMgr.GetCache().GetCache(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	var cached cache.CaptCacheData
	if err := json.Unmarshal([]byte(raw), &cached); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(cached.Data)
	if err != nil {
		t.Fatal(err)
	}
	var block slide.Block
	if err := json.Unmarshal(data, &block); err != nil {
		t.Fatal(err)
	}
	return strconv.Itoa(block.X) + "," + strconv.Itoa(block.Y)
}

func answerForServerCaptcha(t *testing.T, svcCtx *common.SvcContext, key string) string {
	t.Helper()
	raw, err := svcCtx.CacheMgr.GetCache().GetCache(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	var cached cache.CaptCacheData
	if err := json.Unmarshal([]byte(raw), &cached); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(cached.Data)
	if err != nil {
		t.Fatal(err)
	}
	var dots map[int]*click.Dot
	if err := json.Unmarshal(data, &dots); err != nil {
		t.Fatal(err)
	}
	points := make([]string, 0, len(dots)*2)
	for i := 0; i < len(dots); i++ {
		dot := dots[i]
		points = append(points, strconv.Itoa(dot.X+dot.Width/2), strconv.Itoa(dot.Y+dot.Height/2))
	}
	return strings.Join(points, ",")
}
