package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	ufwConf    = "/etc/ufw/ufw.conf"
	ufwProfile = "/etc/ufw/applications.d/toss" // written by install.sh
)

// firewallHint returns advice to print when ufw is on and probably blocks port,
// or "". Reading the actual rules needs root, so this goes by the profile that
// install.sh leaves behind when it opens toss's ports.
func firewallHint(port int) string {
	return ufwHint(port, ufwConf, ufwProfile)
}

func ufwHint(port int, conf, profile string) string {
	b, err := os.ReadFile(conf)
	if err != nil || !ufwEnabled(string(b)) {
		return ""
	}
	if inTossRange(port) {
		if _, err := os.Stat(profile); !errors.Is(err, os.ErrNotExist) {
			return ""
		}
		return "The ufw firewall is on and may block other devices. Run the toss installer again to\n" +
			fmt.Sprintf("open ports %d-%d to your local network:\n", firstPort, lastPort) +
			"  curl -o- https://raw.githubusercontent.com/snyype/toss/main/install.sh | bash"
	}
	return fmt.Sprintf("The ufw firewall is on and may block port %d. To open it to your local network:\n", port) +
		fmt.Sprintf("  for n in 10.0.0.0/8 172.16.0.0/12 192.168.0.0/16; do sudo ufw allow proto tcp from $n to any port %d; done", port)
}

func ufwEnabled(conf string) bool {
	for _, line := range strings.Split(conf, "\n") {
		if strings.EqualFold(strings.TrimSpace(line), "ENABLED=yes") {
			return true
		}
	}
	return false
}
