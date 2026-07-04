package main

import (
	"flag"
	"log"

	"github.com/harshit05090/redis_internals/config"
	"github.com/harshit05090/redis_internals/server"
)

func setupflag() {
	flag.StringVar(&config.Host, "host", "0.0.0.0", "host for dice server")
	flag.IntVar(&config.Port, "port", 7379, "port for dice server")
}
func main() {
	setupflag()
	log.Println("Rolling the dice")
	server.RunSyncTCPServer()
}
