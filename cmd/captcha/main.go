package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/SlavaVdovchenko/service-captcha/config"
	"github.com/SlavaVdovchenko/service-captcha/internal/balancerstub"
	"github.com/SlavaVdovchenko/service-captcha/internal/captcha"
	"github.com/SlavaVdovchenko/service-captcha/internal/ws"
	captchav1 "github.com/SlavaVdovchenko/service-captcha/pkg/pb/captcha/v1"
	"google.golang.org/grpc"
)

func pickPort(min, max int) (int, net.Listener, error) {
	for p := min; p <= max; p++ {
		lis, err := net.Listen("tcp", fmt.Sprintf(":%d", p))
		if err == nil {
			return p, lis, nil
		}
	}
	return 0, nil, fmt.Errorf("no free port in range [%d..%d]", min, max)
}

func main() {
	cfg, err := config.Load()
	if err != nil { log.Fatalf("config: %v", err) }

	port, lis, err := pickPort(cfg.MinPort, cfg.MaxPort)
	if err != nil { log.Fatalf("pick port: %v", err) }
	defer lis.Close()

	store := captcha.NewStore()
	svc := captcha.NewService(store)

	grpcServer := grpc.NewServer()
	captchav1.RegisterCaptchaServiceServer(grpcServer, svc)
	go func() {
		log.Printf("gRPC CaptchaService listening on :%d", port)
		if err := grpcServer.Serve(lis); err != nil { log.Fatalf("grpc serve: %v", err) }
	}()

	hub := &ws.Hub{ Factory: func() (ws.Stream, error) {
		ctx, _ := context.WithTimeout(context.Background(), 10*time.Minute)
		clientSide, serverSide := balancerstub.NewPaired(ctx)
		go func(){ _ = svc.MakeEventStream(serverStreamWrapper{ServerSide: serverSide}) }()
		return clientStreamWrapper{ClientStream: clientSide}, nil
	}}

	mux := http.NewServeMux()
	mux.HandleFunc(cfg.WSPath, hub.ServeWS)
	captcha.RegisterHTTP(mux, svc)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/static/index.html")
	})

	log.Printf("HTTP demo on :%d (open http://localhost:%d), WS on %s", cfg.HTTPPort, cfg.HTTPPort, cfg.WSPath)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.HTTPPort), mux); err != nil { log.Fatal(err) }
}

type serverStreamWrapper struct{ balancerstub.ServerSide }
func (s serverStreamWrapper) Send(ev *captchav1.ServerEvent) error { return s.ServerSide.Send(ev) }
func (s serverStreamWrapper) Recv() (*captchav1.ClientEvent, error) { return s.ServerSide.Recv() }

type clientStreamWrapper struct{ *balancerstub.ClientStream }
func (c clientStreamWrapper) Send(ev *captchav1.ClientEvent) error { return c.ClientStream.Send(ev) }
func (c clientStreamWrapper) Recv() (*captchav1.ServerEvent, error) { return c.ClientStream.Recv() }
