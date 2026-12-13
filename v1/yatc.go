package yatc

import (
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/JustSlowww/yatc/v1/Bencode"
	"github.com/jackpal/bencode-go"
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

type Torrent struct {
	Announce     string
	Encoding     string
	Name         string
	Length       int
	PiecesLength int
	Pieces       string
	InfoHash     [20]byte
}

type Peer struct {
	Ip   string `bencode:"ip"`
	Port int    `bencode:"port"`
}

type TrackerResp struct {
	Interval int    `bencode:"interval"`
	Peers    string `bencode:"peers"`
	PeerList []Peer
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

func (c *Client) GeneratePeerId() ([20]byte, error) {
	var id [20]byte
	_, err := rand.Read(id[:])
	if err != nil {
		return [20]byte{}, err
	}
	return id, nil
}

func (c *Client) BencodeToTorrent(torrent *Bencode.Torrent) (*Torrent, error) {
	var info Bencode.Info
	err := bencode.Unmarshal(bytes.NewReader(torrent.Info), &info)
	if err != nil {
		return nil, err
	}
	t := Torrent{
		Announce:     torrent.Announce,
		Encoding:     torrent.Encoding,
		Name:         info.Name,
		Length:       info.Length,
		PiecesLength: info.PiecesLength,
		Pieces:       info.Pieces,
		InfoHash:     sha1.Sum(torrent.Info),
	}
	return &t, nil
}

func (t *Torrent) GetPeers(peerId [20]byte, port int16) (TrackerResp, error) {
	announceUrl, err := url.Parse(t.Announce)
	if err != nil {
		return TrackerResp{}, err
	}
	q := url.Values{}
	q.Add("info_hash", string(t.InfoHash[:]))
	q.Add("peer_id", string(peerId[:]))
	q.Add("port", strconv.Itoa(int(port)))
	q.Add("uploaded", "0")
	q.Add("downloaded", "0")
	q.Add("compact", "0")
	q.Add("left", strconv.Itoa(t.Length))
	announceUrl.RawQuery = q.Encode()
	request, err := http.NewRequest("GET", announceUrl.String(), nil)
	if err != nil {
		return TrackerResp{}, err
	}
	fmt.Println(announceUrl.String())
	request.Header.Set("User-Agent", "YATC(github.com/JustSlowww/yatc) / 0.1")
	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		return TrackerResp{}, err
	}
	defer resp.Body.Close()
	var track TrackerResp
	err = bencode.Unmarshal(resp.Body, &track)
	if err != nil {
		return TrackerResp{}, err
	}
	type rawPeer struct {
		Ip   [4]byte
		Port uint16
	}
	rawPeers := make([]rawPeer, len(track.Peers)/6)
	err = binary.Read(strings.NewReader(track.Peers), binary.BigEndian, &rawPeers)
	if err != nil {
		return TrackerResp{}, err
	}
	var Peers []Peer
	for _, r := range rawPeers {
		Peers = append(Peers, Peer{
			Ip:   net.IP(r.Ip[:]).String(),
			Port: int(r.Port),
		})
	}
	track.PeerList = Peers
	return track, nil
}
