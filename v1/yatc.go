package yatc

import (
	"fmt"

	"github.com/JustSlowww/yatc/v1/Bencode"
)

type Config struct {
	DownloadDirectory string
	MaxPeers          int
	ListenPort        int
}

type Client struct {
	cfg      Config
	Torrents map[string]bool
}

func NewClient(cfg Config) (*Client, error) {
	torrents := make(map[string]bool)
	return &Client{
		cfg:      cfg,
		Torrents: torrents,
	}, nil
}

func (c *Client) AddTorrent(path string) (*Bencode.Torrent, error) {
	decode, err := Bencode.Decode(path)
	if err != nil {
		return nil, err
	}
	fmt.Println(path)
	return decode, nil
}
