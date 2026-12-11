package main

import (
	"log"

	tc "github.com/JustSlowww/yatc/v1"
)

func main() {
	_, err := tc.NewClient(tc.Config{
		DownloadDirectory: "C:/Users/SlowOnARocket/Downloads/",
		MaxPeers:          512,
		ListenPort:        10000,
	}) // _ is client
	if err != nil {
		log.Println(err.Error())
		return
	}
}
