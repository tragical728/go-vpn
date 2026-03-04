package vpn

import (
	"log"

	"github.com/tragical728/go-vpn/internal/crypto"
	"github.com/tragical728/go-vpn/internal/transport"
	"github.com/tragical728/go-vpn/internal/tunnel"
)

type VPN struct {
	tun    *tunnel.Tunnel
	udp    *transport.UDP
	cipher *crypto.Cipher
}

func New(tun *tunnel.Tunnel, udp *transport.UDP, cipher *crypto.Cipher) *VPN {

	return &VPN{
		tun:    tun,
		udp:    udp,
		cipher: cipher,
	}

}

func (v *VPN) RunClient() {

	buf := make([]byte, 2000)

	for {

		n, err := v.tun.Read(buf)
		if err != nil {
			continue
		}

		nonce, _ := crypto.RandomNonce()

		data := v.cipher.Encrypt(nonce, buf[:n])

		packet := append(nonce, data...)

		v.udp.Write(packet)

	}
}

func (v *VPN) RunServer() {

	buf := make([]byte, 2000)

	for {

		n, _, err := v.udp.Read(buf)
		if err != nil {
			continue
		}

		nonce := buf[:12]
		data := buf[12:n]

		plain, err := v.cipher.Decrypt(nonce, data)
		if err != nil {
			continue
		}

		_, err = v.tun.Write(plain)
		if err != nil {
			log.Println(err)
		}

	}
}
