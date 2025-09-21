package captcha

import (
	"encoding/json"
	"net/http"
	"strconv"

	captchav1 "github.com/SlavaVdovchenko/service-captcha/pkg/pb/captcha/v1"
)

func RegisterHTTP(mux *http.ServeMux, svc *Service) {
	mux.HandleFunc("/new", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("complexity")
		c, _ := strconv.Atoi(q)
		resp, err := svc.NewChallenge(r.Context(), &captchav1.ChallengeRequest{Complexity: int32(c)})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"challenge_id": resp.GetChallengeId(),
			"html":         resp.GetHtml(),
		})
	})
}
