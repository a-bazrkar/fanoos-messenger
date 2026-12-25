package errs

import "github.com/a-bazrkar/fanoos-messenger/backend/internal/packages/errcore"

type Device struct{}

func (Device) NotFound() errcore.Definition {
	return errcore.Def(DeviceNotFoundCode, DeviceNotFoundKey, NotFoundCategory, "Device not found")
}
