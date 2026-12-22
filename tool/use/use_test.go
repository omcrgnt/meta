package use_test

import (
	"reflect"
	"testing"

	"github.com/omcrgnt/app"
	"github.com/omcrgnt/logger"
	ophttp "github.com/omcrgnt/ops/transport/http"
	"github.com/omcrgnt/res/unique"
	"github.com/omcrgnt/runner"
	"github.com/omcrgnt/telemetry"

	_ "github.com/omcrgnt/meta/tool/use"
)

func TestInit_registersToolPlatform(t *testing.T) {
	reg := unique.Global()

	if _, err := reg.GetOneByType(reflect.TypeOf((*app.App)(nil))); err != nil {
		t.Fatalf("app: %v", err)
	}
	if _, err := reg.GetOneByType(reflect.TypeOf((*runner.Runner)(nil))); err != nil {
		t.Fatalf("runner: %v", err)
	}
	if _, err := reg.GetOneByInterface(reflect.TypeOf((*logger.Logger)(nil)).Elem()); err != nil {
		t.Fatalf("logger: %v", err)
	}
	if _, err := reg.GetOneByType(reflect.TypeOf((*telemetry.Provider)(nil))); err == nil {
		t.Fatal("telemetry provider must not be registered by tool/use")
	}
	if _, err := reg.GetOneByType(reflect.TypeOf((*ophttp.Server)(nil))); err == nil {
		t.Fatal("ops HTTP server must not be registered by tool/use")
	}
}
