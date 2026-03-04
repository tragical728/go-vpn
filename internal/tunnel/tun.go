package tunnel

import (
	"github.com/songgao/water"
)

type Tunnel struct {
	iface *water.Interface
}

func Create() (*Tunnel, error) {

	config := water.Config{
		DeviceType: water.TUN,
	}

	iface, err := water.New(config)
	if err != nil {
		return nil, err
	}

	return &Tunnel{
		iface: iface,
	}, nil
}

func (t *Tunnel) Read(buf []byte) (int, error) {
	return t.iface.Read(buf)
}

func (t *Tunnel) Write(buf []byte) (int, error) {
	return t.iface.Write(buf)
}

func (t *Tunnel) Name() string {
	return t.iface.Name()
}
