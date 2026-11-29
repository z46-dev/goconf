package main

import (
	"fmt"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/z46-dev/goconf"
)

type Configuration struct {
	HostIPv4 string `json:"host_ipv4" validate:"required,ipv4"`
	HostIPv6 string `json:"host_ipv6" validate:"required,ipv6"`
	HostPort int    `json:"host_port" validate:"required,gt=0,lt=65536"`
	SSL      struct {
		Enabled  bool   `json:"enabled"`
		CertPath string `json:"cert_path" validate:"required_if=SSL.Enabled true"`
		KeyPath  string `json:"key_path" validate:"required_if=SSL.Enabled true"`
	}
}

func resolveToWhereThisProgramIs() (filename string) {
	var ok bool
	if _, filename, _, ok = runtime.Caller(0); !ok {
		panic(fmt.Sprintf("failed to resolve caller info: %v", ok))
	}

	filename = strings.TrimSuffix(filename, "main.go")
	return
}

func main() {
	var (
		configFilePath string        = path.Join(resolveToWhereThisProgramIs(), "config.json")
		start          time.Time     = time.Now()
		config         Configuration = goconf.MustLoadConfig[Configuration](configFilePath, goconf.WithFormat(goconf.FormatJSON))
	)

	fmt.Printf("filePath=%s\ntime=%s\nConfiguration%+v\n", configFilePath, time.Since(start), config)
}
