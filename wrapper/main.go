package main

import (
	"fmt"
	"log"

	tc "github.com/JustSlowww/yatc/v1"
)

func main() {
	c, err := tc.NewClient(tc.Config{
		DownloadDirectory: "C:/Users/SlowOnARocket/Downloads/",
		MaxPeers:          512,
		ListenPort:        10000,
	})
	if err != nil {
		log.Println("Failed to create a new client: " + err.Error())
		return
	}
	id, err := c.GeneratePeerId()
	if err != nil {
		log.Println("GenPeerID error: " + err.Error())
		return
	}
	t, err := c.AddTorrent("C:\\Users\\SlowOnARocket\\Downloads\\LO.torrent")
	if err != nil {
		log.Println("AddTorrent Error: " + err.Error())
		return
	}
	torrent, err := c.BencodeToTorrent(t)
	if err != nil {
		log.Println("BencodeToTorrent Error: " + err.Error())
		return
	}
	peers, err := torrent.GetPeers(id, int16(6883))
	if err != nil {
		log.Println("Get Peers Error: " + err.Error())
		return
	}
	fmt.Println(peers.Interval)
	fmt.Println(peers.PeerList)
}
