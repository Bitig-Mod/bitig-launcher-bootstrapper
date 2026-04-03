//go:build darwin

package app

import "os/exec"

func startMacApp(appPath string) error {
	cmd := exec.Command("open", appPath)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Start()
}
