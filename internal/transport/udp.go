package transport

import (
	"net"
)

type UDP struct {
	conn *net.UDPConn
}

func Listen(addr string) (*UDP, error) {

	a, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP("udp", a)

	if err != nil {
		return nil, err
	}

	return &UDP{conn: conn}, nil
}

func Dial(addr string) (*UDP, error) {

	a, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}

	conn, err := net.DialUDP("udp", nil, a)

	if err != nil {
		return nil, err
	}

	return &UDP{conn: conn}, nil
}

func (u *UDP) Read(buf []byte) (int, *net.UDPAddr, error) {

	return u.conn.ReadFromUDP(buf)

}

func (u *UDP) Write(buf []byte) (int, error) {

	return u.conn.Write(buf)

}
