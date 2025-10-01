package dpkg

import (
	"urus.city/common/go/exec"
	"urus.city/projects/hardware/controller/pkg"
)

// Config ...
type Config struct {
	Filename       string
	Signature      string
	Validator      pkg.SignatureValidator
	CommandFactory exec.NewCommandFn
}
