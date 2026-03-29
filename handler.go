package wallet

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct {
	repo *Repository
	mux  *http.ServeMux
}

func NewHandler(repo *Repository) *Handler {
	h := &Handler{repo: repo, mux: http.NewServeMux()}
	h.mux.HandleFunc("POST /wallets", h.createWallet)
	h.mux.HandleFunc("GET /wallets/{id}", h.getWallet)
	h.mux.HandleFunc("POST /wallets/{id}/deposit", h.deposit)
	h.mux.HandleFunc("POST /wallets/{id}/withdraw", h.withdraw)
	h.mux.HandleFunc("POST /wallets/{id}/freeze", h.freeze)
	return h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

type createRequest struct {
	ID      string `json:"id"`
	OwnerID string `json:"owner_id"`
	Balance int64  `json:"balance"`
}

type amountRequest struct {
	Amount int64 `json:"amount"`
}

type walletResponse struct {
	ID      string `json:"id"`
	OwnerID string `json:"owner_id"`
	Balance int64  `json:"balance"`
	Status  string `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, errorResponse{Error: msg})
}

func walletToResponse(wl *Wallet) walletResponse {
	return walletResponse{
		ID:      string(wl.ID()),
		OwnerID: string(wl.OwnerID()),
		Balance: wl.Balance(),
		Status:  string(wl.Status()),
	}
}

func domainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidAmount):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrWalletFrozen):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrInsufficientBalance):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func (h *Handler) createWallet(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.ID == "" || req.OwnerID == "" {
		writeError(w, http.StatusBadRequest, "id and owner_id are required")
		return
	}
	if h.repo.Exists(WalletID(req.ID)) {
		writeError(w, http.StatusConflict, "wallet already exists")
		return
	}
	wl := NewWallet(WalletID(req.ID), OwnerID(req.OwnerID), req.Balance)
	if err := h.repo.Save(wl); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusCreated, walletToResponse(wl))
}

func (h *Handler) getWallet(w http.ResponseWriter, r *http.Request) {
	id := WalletID(r.PathValue("id"))
	wl, ok := h.repo.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "wallet not found")
		return
	}
	writeJSON(w, http.StatusOK, walletToResponse(wl))
}

func (h *Handler) deposit(w http.ResponseWriter, r *http.Request) {
	id := WalletID(r.PathValue("id"))
	wl, ok := h.repo.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "wallet not found")
		return
	}
	var req amountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := wl.Deposit(req.Amount); err != nil {
		domainError(w, err)
		return
	}
	if err := h.repo.Save(wl); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, walletToResponse(wl))
}

func (h *Handler) withdraw(w http.ResponseWriter, r *http.Request) {
	id := WalletID(r.PathValue("id"))
	wl, ok := h.repo.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "wallet not found")
		return
	}
	var req amountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if err := wl.Withdraw(req.Amount); err != nil {
		domainError(w, err)
		return
	}
	if err := h.repo.Save(wl); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, walletToResponse(wl))
}

func (h *Handler) freeze(w http.ResponseWriter, r *http.Request) {
	id := WalletID(r.PathValue("id"))
	wl, ok := h.repo.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "wallet not found")
		return
	}
	if err := wl.Freeze(); err != nil {
		domainError(w, err)
		return
	}
	if err := h.repo.Save(wl); err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, walletToResponse(wl))
}
