package balancerstub

import (
	"context"
	"io"

	captchav1 "github.com/SlavaVdovchenko/service-captcha/pkg/pb/captcha/v1"
)

type inmemStream struct {
	ctx context.Context
	toServer chan *captchav1.ClientEvent
	toClient chan *captchav1.ServerEvent
}

func (s *inmemStream) Context() context.Context { return s.ctx }

type ServerSide interface {
	Send(*captchav1.ServerEvent) error
	Recv() (*captchav1.ClientEvent, error)
	Context() context.Context
}

func (s *inmemStream) Send(ev *captchav1.ServerEvent) error {
	select { case <-s.ctx.Done(): return io.EOF; case s.toClient <- ev: return nil }
}

func (s *inmemStream) Recv() (*captchav1.ClientEvent, error) {
	select { case <-s.ctx.Done(): return nil, io.EOF; case ev := <-s.toServer: return ev, nil }
}

type ClientStream struct {
	ctx context.Context
	toServer chan *captchav1.ClientEvent
	toClient chan *captchav1.ServerEvent
}

func (c *ClientStream) Send(ev *captchav1.ClientEvent) error {
	select { case <-c.ctx.Done(): return io.EOF; case c.toServer <- ev: return nil }
}
func (c *ClientStream) Recv() (*captchav1.ServerEvent, error) {
	select { case <-c.ctx.Done(): return nil, io.EOF; case ev := <-c.toClient: return ev, nil }
}

func NewPaired(ctx context.Context) (*ClientStream, ServerSide) {
	toServer := make(chan *captchav1.ClientEvent, 16)
	toClient := make(chan *captchav1.ServerEvent, 16)
	return &ClientStream{ctx: ctx, toServer: toServer, toClient: toClient},
		&inmemStream{ctx: ctx, toServer: toServer, toClient: toClient}
}
