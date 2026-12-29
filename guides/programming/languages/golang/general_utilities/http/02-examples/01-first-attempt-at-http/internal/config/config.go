package config

import (
	"cmp"
	"os"
)

// 1. this file usually holds the config of whole project
// 2. when config.go gets too big and has different parts of it associated with different locations
//    in the project, you can create a separate server_config.go, user_config.go, .etc and then
//    create a struct here like:
//
//	  type Config struct {
//	      Server ServerConfig
//        User UserConfig
//    }
//
//    this is usually done if config.go gets really big

type SrvCfg struct {
	HTTPAddr string
}

type UsrCfg struct {
	// to be done
}

func LoadSrvCfg() SrvCfg {
	// an empty Addr would mean port 80, so have a default
	addr := cmp.Or(os.Getenv("HTTP_ADDR"), ":8080")

	return SrvCfg{
		HTTPAddr: addr,
	}
}
