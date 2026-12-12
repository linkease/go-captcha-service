package logic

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
	"go.uber.org/zap"
)

func newClickLogicForTest(t *testing.T) (*ClickCaptLogic, *cache.CacheManager) {
	t.Helper()
	cacheMgr, err := cache.NewCacheManager(&cache.CacheMgrParams{
		Type: cache.CacheTypeMemory, KeyPrefix: "TEST_CAPTCHA_DATA:",
		Ttl: time.Minute, CleanInt: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	captcha, err := gocaptcha.Setup(&gocaptchaconfig.DynamicCaptchaConfig{Config: gocaptchaconfig.DefaultConfig()})
	if err != nil {
		cacheMgr.Close()
		t.Fatal(err)
	}
	svcCtx := &common.SvcContext{
		CacheMgr: cacheMgr, DynamicConfig: config.DefaultDynamicConfig(),
		Logger: zap.NewNop(), Captcha: captcha,
	}
	return NewClickCaptLogic(svcCtx), cacheMgr
}

func answerForClickCaptcha(t *testing.T, cacheMgr *cache.CacheManager, key string) string {
	t.Helper()
	raw, err := cacheMgr.GetCache().GetCache(context.Background(), key)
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

func TestClickCaptchaRoundTripWithMemoryCache(t *testing.T) {
	logic, cacheMgr := newClickLogicForTest(t)
	defer cacheMgr.Close()

	data, err := logic.GetData(context.Background(), "click-default-ch")
	if err != nil {
		t.Fatal(err)
	}
	if data.CaptchaKey == "" {
		t.Fatal("captcha key is empty")
	}

	ok, err := logic.CheckData(context.Background(), data.CaptchaKey, answerForClickCaptcha(t, cacheMgr, data.CaptchaKey))
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("correct click answer was rejected")
	}
}

func TestClickCaptchaRejectsUnknownTypeAndWrongAnswer(t *testing.T) {
	logic, cacheMgr := newClickLogicForTest(t)
	defer cacheMgr.Close()

	if _, err := logic.GetData(context.Background(), "does-not-exist"); err == nil {
		t.Fatal("unknown captcha type must fail")
	}
	data, err := logic.GetData(context.Background(), "click-default-ch")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := logic.CheckData(context.Background(), data.CaptchaKey, "0,0")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("wrong click answer was accepted")
	}
}
