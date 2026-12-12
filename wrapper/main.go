package main

import (
	"fmt"
	"log"
	"strconv"

	tc "github.com/JustSlowww/yatc/v1"
)

func main() {
	c, err := tc.NewClient(tc.Config{
		DownloadDirectory: "C:/Users/SlowOnARocket/Downloads/",
		MaxPeers:          512,
		ListenPort:        10000,
	}) // _ is client
	if err != nil {
		log.Println(err.Error())
		return
	}
	t, err := c.AddTorrent("C:/Users/SlowOnARocket/Downloads/obs.torrent")
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	fmt.Println("Pieces Length: " + strconv.Itoa(t.Info.PiecesLength))
	fmt.Println("Name: " + t.Info.Name)
	fmt.Println("Length: " + strconv.Itoa(t.Info.Length))
	fmt.Printf("File Entries: %v", t.Info.FileEntry)

}
