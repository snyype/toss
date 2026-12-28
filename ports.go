package main

import (
	"fmt"
	"net"
)

// Toss listens on the first free port of this small fixed range, so links keep
// the same port between runs and a firewall has to be opened only once. The
// range avoids the usual dev-server ports (opening those would expose other
// programs) and stays below the ports systems hand out for random use.
// install.sh opens the same range: keep TOSS_PORTS there in sync.
const (
	firstPort = 28080
	lastPort  = 28089
)

func inTossRange(port int) bool { return port >= firstPort && port <= lastPort }

// listen opens the port to share on. port is the -p value; explicit says
// whether the user gave it. A busy port falls back to toss's range, and only
// when that is full to a random free port.
func listen(port int, explicit bool) (net.Listener, error) {
	if explicit {
		ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
		if err == nil {
			return ln, nil
		}
		fmt.Printf("Cannot use port %d (%v), picking another one...\n", port, err)
	}
	for p := firstPort; p <= lastPort; p++ {
		if ln, err := net.Listen("tcp", fmt.Sprintf(":%d", p)); err == nil {
			return ln, nil
		}
	}
	fmt.Printf("Ports %d-%d are all busy, picking a random free port...\n", firstPort, lastPort)
	return net.Listen("tcp", ":0")
}
