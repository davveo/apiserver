package lock

import "errors"

var (
	// ErrLockTimeout 锁获取超时
	ErrLockTimeout = errors.New("lock timeout")
	// ErrLockNotHeld 锁未被持有
	ErrLockNotHeld = errors.New("lock not held")
	// ErrLockAlreadyHeld 锁已被其他进程持有
	ErrLockAlreadyHeld = errors.New("lock already held by another process")
	// ErrInvalidValue 锁的值无效
	ErrInvalidValue = errors.New("invalid lock value")
	// ErrLockExpired 锁已过期
	ErrLockExpired = errors.New("lock expired")
)