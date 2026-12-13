package Bencode

import (
	"os"

	"github.com/jackpal/bencode-go"
)

type FileEntry struct {
	Length int      `bencode:"length"`
	Path   []string `bencode:"path"`
}

type Info struct {
	Name   string `bencode:"name"`
	Length int    `bencode:"length"`
	// FileEntry    []FileEntry `bencode:"files"`
	PiecesLength int    `bencode:"piece length"`
	Pieces       string `bencode:"pieces"`
}

type Torrent struct {
	Announce string             `bencode:"announce"`
	Encoding string             `bencode:"encoding"`
	Info     bencode.RawMessage `bencode:"info"`
}

func Decode(path string) (*Torrent, error) {
	var t Torrent
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	err = bencode.Unmarshal(file, &t)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
