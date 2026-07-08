package control

import (
	"os"
	"testing"

	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	if os.Getenv("poseidonix_CREDENTIALS_STORE") == "" {
		_ = os.Setenv("poseidonix_CREDENTIALS_STORE", "file")
	}
	goleak.VerifyTestMain(m)
}
