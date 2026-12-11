package server

import (
	"emperror.dev/errors"
)

var (
	ErrIsRunning            = errors.New("服务器已在运行")
	ErrSuspended            = errors.New("服务器当前已被暂停")
	ErrServerIsInstalling   = errors.New("服务器当前正在安装")
	ErrServerIsTransferring = errors.New("服务器当前正在转移")
	ErrServerIsRestoring    = errors.New("服务器当前正在恢复备份")
)

type crashTooFrequent struct{}

func (e *crashTooFrequent) Error() string {
	return "server has crashed too soon after the last detected crash"
}

func IsTooFrequentCrashError(err error) bool {
	_, ok := err.(*crashTooFrequent)

	return ok
}

type serverDoesNotExist struct{}

func (e *serverDoesNotExist) Error() string {
	return "server does not exist on remote system"
}

func IsServerDoesNotExistError(err error) bool {
	_, ok := err.(*serverDoesNotExist)

	return ok
}
