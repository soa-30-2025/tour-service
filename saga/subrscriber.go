package saga

import (
	"github.com/nats-io/nats.go"
)

type Subscriber struct {
	nc *nats.Conn
}

func NewSubscriber(nc *nats.Conn) *Subscriber {
	return &Subscriber{nc: nc}
}

func (s *Subscriber) Subscribe(subject string, handler func(msg []byte)) error {
	_, err := s.nc.Subscribe(subject, func(m *nats.Msg) {
		handler(m.Data)
	})
	return err
}
