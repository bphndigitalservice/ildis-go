package feature_test

import (
	"os"
	"testing"

	"app/tests"
)

func TestMain(m *testing.M) {
	code := m.Run()
	tests.StopLegacyMySQL()
	os.Exit(code)
}
