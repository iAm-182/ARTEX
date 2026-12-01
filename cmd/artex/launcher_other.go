//go:build !windows

package main

const isWindowsDesktop = false

func prepareDesktopLaunch()         {}
func openDashboardBrowser(string)   {}
func scheduleSelfRelaunch([]string) {}
func pauseOnOwnConsoleIfError(int)  {}
