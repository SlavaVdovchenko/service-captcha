package captcha

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"log"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/google/uuid"
	captchav1 "github.com/SlavaVdovchenko/service-captcha/pkg/pb/captcha/v1"
)

//go:embed ../../web/templates/*
var templFS embed.FS

type Challenge struct {
	ID         string
	Target     int // 0..10000
	Complexity int // 0..100
	CreatedAt  time.Time
	Resolved   bool
	Confidence int // 0..100
}

type Store struct {
	mu sync.RWMutex
	m  map[string]*Challenge
}

func NewStore() *Store { return &Store{m: make(map[string]*Challenge)} }

func (s *Store) Put(ch *Challenge) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.m[ch.ID] = ch
}

func (s *Store) Get(id string) (*Challenge, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	ch, ok := s.m[id]
	return ch, ok
}

func (s *Store) Resolve(id string, confidence int) {
	s.mu.Lock(); defer s.mu.Unlock()
	if ch, ok := s.m[id]; ok {
		ch.Resolved = true
		ch.Confidence = confidence
	}
}

type Service struct {
	captchav1.UnimplementedCaptchaServiceServer
	Store *Store
	tpl   *template.Template
}

func NewService(store *Store) *Service {
	t := template.Must(template.ParseFS(templFS, "web/templates/iframe.html"))
	return &Service{Store: store, tpl: t}
}

func (s *Service) NewChallenge(ctx context.Context, req *captchav1.ChallengeRequest) (*captchav1.ChallengeResponse, error) {
	complexity := req.GetComplexity()
	if complexity < 0 { complexity = 0 }
	if complexity > 100 { complexity = 100 }
	id := uuid.NewString()
	target := rand.IntN(10001)

	ch := &Challenge{ID: id, Target: target, Complexity: int(complexity), CreatedAt: time.Now()}
	s.Store.Put(ch)

	type data struct { ChallengeID string; Target int }
	d := data{ChallengeID: id, Target: target}
	var out bytesBuffer
	if err := s.tpl.ExecuteTemplate(&out, "iframe.html", d); err != nil {
		return nil, fmt.Errorf("render iframe: %w", err)
	}
	return &captchav1.ChallengeResponse{ChallengeId: id, Html: out.String()}, nil
}

type bytesBuffer struct{ b []byte }
func (bb *bytesBuffer) Write(p []byte) (int, error) { bb.b = append(bb.b, p...); return len(p), nil }
func (bb *bytesBuffer) String() string { return string(bb.b) }

func (s *Service) MakeEventStream(stream captchav1.CaptchaService_MakeEventStreamServer) error {
	for {
		ev, err := stream.Recv()
		if err != nil { return err }
		switch ev.GetEventType() {
		case captchav1.ClientEvent_FRONTEND_EVENT, captchav1.ClientEvent_BALANCER_EVENT:
			chID := ev.GetChallengeId()
			if ch, ok := s.Store.Get(chID); ok {
				data := ev.GetData()
				if len(data) >= 2 {
					pos := int(data[0]) | int(data[1]&0x3F)<<8
					if pos < 0 { pos = 0 }
					if pos > 10000 { pos = 10000 }
					window := 300 - ch.Complexity*20
					if window < 100 { window = 100 }
					diff := pos - ch.Target; if diff < 0 { diff = -diff }
					if diff <= window {
						conf := 100 - (diff * 100 / window); if conf < 50 { conf = 50 }
						s.Store.Resolve(chID, conf)
						res := &captchav1.ServerEvent{
							Event: &captchav1.ServerEvent_Result{
								Result: &captchav1.ServerEvent_ChallengeResult{
									ChallengeId: chID, ConfidencePercent: int32(conf),
								},
							},
						}
						if err := stream.Send(res); err != nil { log.Printf("send result: %v", err) }
					}
				}
			}
		case captchav1.ClientEvent_CONNECTION_CLOSED:
		default:
		}
	}
}
