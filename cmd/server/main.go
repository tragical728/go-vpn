package main

import (
	"encoding/hex"
	"log"

	"github.com/tragical728/go-vpn/internal/config"
	"github.com/tragical728/go-vpn/internal/crypto"
	"github.com/tragical728/go-vpn/internal/transport"
	"github.com/tragical728/go-vpn/internal/tunnel"
	"github.com/tragical728/go-vpn/internal/vpn"
)

func main() {

	cfg, err := config.LoadServer("configs/server.yaml")
	if err != nil {
		log.Fatal(err)
	}

	key, err := hex.DecodeString(cfg.Key)
	if err != nil {
		log.Fatal(err)
	}

	cipher, err := crypto.New(key)
	if err != nil {
		log.Fatal(err)
	}

	// Создаем TUN интерфейс
	tun, err := tunnel.Create()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("TUN interface created:", tun.Name())

	udp, err := transport.Listen(cfg.Listen)
	if err != nil {
		log.Fatal(err)
	}

	v := vpn.New(tun, udp, cipher)

	log.Println("VPN server started")

	v.RunServer()
}
