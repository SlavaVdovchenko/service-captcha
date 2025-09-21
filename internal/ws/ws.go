package ws

import (
	"encoding/binary"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	captchav1 "github.com/SlavaVdovchenko/service-captcha/pkg/pb/captcha/v1"
)

type Stream interface {
	Send(*captchav1.ClientEvent) error
	Recv() (*captchav1.ServerEvent, error)
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Hub struct{ Factory func() (Stream, error) }

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "upgrade failed", http.StatusBadRequest)
		return
	}
	stream, err := h.Factory()
	if err != nil {
		_ = conn.WriteMessage(websocket.TextMessage, []byte("failed to open stream"))
		conn.Close()
		return
	}
	var wg sync.WaitGroup
	wg.Add(2)
	go func(){
		defer wg.Done()
		for {
			mt, msg, err := conn.ReadMessage()
			if err != nil { log.Printf("ws read: %v", err); return }
			if mt != websocket.BinaryMessage || len(msg) < 3 { continue }
			lid := int(msg[2]); if 3+lid > len(msg) { continue }
			data := msg[:2]
			chID := string(msg[3:3+lid])
			ev := &captchav1.ClientEvent{EventType: captchav1.ClientEvent_FRONTEND_EVENT, ChallengeId: chID, Data: data}
			if err := stream.Send(ev); err != nil { log.Printf("grpc send: %v", err); return }
		}
	}()
	go func(){
		defer wg.Done()
		for {
			out, err := stream.Recv()
			if err != nil { log.Printf("grpc recv: %v", err); return }
			switch ev := out.Event.(type){
			case *captchav1.ServerEvent_Result:
				buf := make([]byte, 1+2+1+len(ev.Result.ChallengeId))
				buf[0]=1
				binary.BigEndian.PutUint16(buf[1:3], uint16(ev.Result.ConfidencePercent))
				buf[3]=byte(len(ev.Result.ChallengeId))
				copy(buf[4:], []byte(ev.Result.ChallengeId))
				_ = conn.WriteMessage(websocket.BinaryMessage, buf)
			case *captchav1.ServerEvent_ClientJs:
				code := []byte(ev.ClientJs.JsCode)
				buf := make([]byte, 1+2+len(code)); buf[0]=2
				binary.BigEndian.PutUint16(buf[1:3], uint16(len(code)))
				copy(buf[3:], code); _ = conn.WriteMessage(websocket.BinaryMessage, buf)
			case *captchav1.ServerEvent_ClientData:
				d := ev.ClientData.Data
				buf := make([]byte, 1+2+len(d)); buf[0]=3
				binary.BigEndian.PutUint16(buf[1:3], uint16(len(d)))
				copy(buf[3:], d); _ = conn.WriteMessage(websocket.BinaryMessage, buf)
			}
		}
	}()
	wg.Wait(); conn.Close()
}
