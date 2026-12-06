package service

import (
	"errors"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/gin-gonic/gin"
)

func TestCaptchaWebEngineFactoryReturnsConfigurationErrors(t *testing.T) {
	cause := errors.New("write_captcha.traffic_scene_id is required")
	for _, limit := range []int{0, 10} {
		makeEngine, err := captchaWebEngineFactory(&conf.WriteCaptchaConf{TrafficLimit: limit}, func() (*postcaptcha.Gate, error) {
			return nil, cause
		})
		if makeEngine != nil || !errors.Is(err, cause) ||
			err.Error() != "invalid write_captcha startup configuration: "+cause.Error() {
			t.Fatalf("limit %d: expected contextual configuration error, got %v", limit, err)
		}
	}
}

func TestCaptchaWebEngineFactoryRegistersTrafficOnlyWhenEnabled(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit int
		gate  *postcaptcha.Gate
		want  int
	}{
		{name: "provider off", limit: 10},
		{name: "no traffic challenge", gate: &postcaptcha.Gate{}},
		{name: "traffic challenge enabled", gate: &postcaptcha.Gate{}, limit: 10, want: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			loads := 0
			makeEngine, err := captchaWebEngineFactory(&conf.WriteCaptchaConf{TrafficLimit: tc.limit}, func() (*postcaptcha.Gate, error) {
				loads++
				return tc.gate, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, engine := range []*gin.Engine{makeEngine(), makeEngine()} {
				got := 0
				for _, route := range engine.Routes() {
					if route.Path == trafficPath {
						got++
					}
				}
				if got != tc.want {
					t.Fatalf("got %d traffic routes, want %d", got, tc.want)
				}
			}
			if loads != 1 {
				t.Fatalf("loaded the provider %d times, want once", loads)
			}
		})
	}
}
