//go:build !linux

package main

func firewallHint(port int) string { return "" }
