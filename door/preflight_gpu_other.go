//go:build !darwin

package door

type localGPU struct{}

func (localGPU) DeviceName() (string, bool) { return "", false }
