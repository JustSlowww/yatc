package Bencode

import "os"
import bencode "github.com/jackpal/bencode-go"

func Decode(path string) {
	Reader, err := os.Open(path)
	if err != nil {
		return
	}
	defer Reader.Close()
	_, err = bencode.Decode(Reader)
	if err != nil {
		return
	}
}
