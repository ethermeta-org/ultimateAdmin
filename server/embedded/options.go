package embedded

import (
	"github.com/ethermeta-org/ultimateAdmin/server/controller"
	"go.uber.org/zap"
)

type Options struct {
	ListenAddress string
	DataDir       string
	WebDir        string
	TLSEnabled    bool
	TLSCertFile   string
	TLSKeyFile    string
	NodeName      string
	InitUsername  string
	InitPassword  string
	Provider      controller.ControllerProvider
	Logger        *zap.Logger
	OnFatal       func(error)
}
