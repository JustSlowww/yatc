package yatc

import "fmt"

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

func (c *Client) AddTorrent(path string) {
	fmt.Println(path)
}
