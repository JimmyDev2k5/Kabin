package acp

import "golang.org/x/sys/unix"

func PlannerPlatform() bool {
	v, e := unix.Sysctl("kern.osproductversion")
	return e == nil && v == "26.7.1"
}
