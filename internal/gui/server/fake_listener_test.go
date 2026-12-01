package server

import (
	"errors"
	"net"
)

// fakeListener reports an address without opening it.
type fakeListener struct {
	ip   string
	port int
}

func (f fakeListener) Accept() (net.Conn, error) { return nil, errors.New("fake listener") }
func (f fakeListener) Close() error              { return nil }
func (f fakeListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP(f.ip), Port: f.port}
}
