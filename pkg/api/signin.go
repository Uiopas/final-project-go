package api

import (
	"encoding/json"
	"net/http"
)

type SigninRequest struct {
	Password string `json:"password"`
}

type SigninResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req SigninRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, SigninResponse{Error: "Неверный пароль"})
		return
	}

	pass := appConfig.Password

	if pass == "" {
		token, err := makeJWT("")
		if err != nil {
			writeJSON(w, SigninResponse{Error: err.Error()})
			return
		}
		writeJSON(w, SigninResponse{Token: token})
		return
	}

	if req.Password != pass {
		writeJSON(w, SigninResponse{Error: "Неверный пароль"})
		return
	}

	token, err := makeJWT(pass)
	if err != nil {
		writeJSON(w, SigninResponse{Error: err.Error()})
		return
	}

	writeJSON(w, SigninResponse{Token: token})
}
