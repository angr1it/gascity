package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func openManagedDoltLifecycleLock(cityPath string) (*os.File, managedDoltRuntimeLayout, error) {
	layout, err := resolveManagedDoltRuntimeLayout(cityPath)
	if err != nil {
		return nil, managedDoltRuntimeLayout{}, err
	}
	if err := os.MkdirAll(filepath.Dir(layout.LockFile), 0o755); err != nil {
		return nil, managedDoltRuntimeLayout{}, fmt.Errorf("create managed dolt lock dir: %w", err)
	}
	f, err := os.OpenFile(layout.LockFile, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, managedDoltRuntimeLayout{}, fmt.Errorf("open managed dolt lock: %w", err)
	}
	return f, layout, nil
}

// acquireManagedDoltStartLock takes the lock on the same open file description
// as the calling shim, or on a new descriptor for a direct helper invocation.
func acquireManagedDoltStartLock(cityPath string, inherited bool) (*os.File, error) {
	f, layout, err := openManagedDoltLifecycleLock(cityPath)
	if err != nil {
		return nil, err
	}
	if inherited {
		want, err := f.Stat()
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		syscall.CloseOnExec(3)
		f = os.NewFile(3, layout.LockFile)
		if f == nil {
			return nil, fmt.Errorf("missing shim lock on fd 3")
		}
		got, err := f.Stat()
		if err != nil || !os.SameFile(want, got) {
			_ = f.Close()
			return nil, fmt.Errorf("fd 3 does not name the managed dolt lifecycle lock")
		}
	}
	locked, err := tryManagedDoltLifecycleLock(f)
	if !locked {
		_ = f.Close()
		if err == nil {
			err = fmt.Errorf("managed dolt lifecycle is busy")
		}
		return nil, err
	}
	return f, nil
}

func tryManagedDoltLifecycleLock(f *os.File) (bool, error) {
	if f == nil {
		return false, fmt.Errorf("nil managed dolt lock file")
	}
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
		return false, nil
	}
	return false, fmt.Errorf("lock managed dolt lifecycle: %w", err)
}

func releaseManagedDoltLifecycleLock(f *os.File) {
	if f == nil {
		return
	}
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	_ = f.Close()
}
