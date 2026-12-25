//go:build windows

package main

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

const (
	errorLogonFailure        = syscall.Errno(1326)
	errorLogonTypeNotGranted = syscall.Errno(1385)
	logon32LogonBatch        = 4
)

// verifyBatchLogon performs the logon Task Scheduler will need at the scheduled
// time. RegisterTask reports a missing batch logon right only as a success code,
// so without this check a job that can never start would look registered.
func verifyBatchLogon(account, password string) error {
	domain, user, ok := strings.Cut(account, `\`)
	if !ok {
		domain, user = ".", account
	}
	var args [3]*uint16
	for i, value := range []string{user, domain, password} {
		p, err := syscall.UTF16PtrFromString(value)
		if err != nil {
			return err
		}
		args[i] = p
	}
	var token syscall.Token
	granted, _, callErr := advapi32.NewProc("LogonUserW").Call(uintptr(unsafe.Pointer(args[0])), uintptr(unsafe.Pointer(args[1])), uintptr(unsafe.Pointer(args[2])), logon32LogonBatch, 0, uintptr(unsafe.Pointer(&token)))
	if granted != 0 {
		return token.Close()
	}
	switch {
	case errors.Is(callErr, errorLogonFailure):
		return fmt.Errorf("Windows rejected the password for %s; a PIN is not the account password: %w", account, callErr)
	case errors.Is(callErr, errorLogonTypeNotGranted):
		return fmt.Errorf("%s lacks the \"Log on as a batch job\" right that signed-out execution needs: %w", account, callErr)
	}
	return fmt.Errorf("batch logon check for %s: %w", account, windowsCallError(callErr))
}
