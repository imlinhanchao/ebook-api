package api

import (
	"net/http"
	"strings"

	"github.com/imlinhanchao/ebook-api/internal/providers"
)

func (s *Server) handleFeedGET(w http.ResponseWriter, r *http.Request) {
	page := atoi(r.URL.Query().Get("page"), 1)
	s.executeFeed(w, r, page, "", nil)
}

func (s *Server) handleFeedPOST(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Page            int                   `json:"page"`
		CredentialToken string                `json:"credential_token"`
		Credentials     providers.Credentials `json:"credentials"`
	}
	if !decodeJSON(w, r, &body, true) {
		return
	}
	page := body.Page
	if page <= 0 {
		page = atoi(r.URL.Query().Get("page"), 1)
	}
	s.executeFeed(w, r, page, body.CredentialToken, body.Credentials)
}

func (s *Server) executeFeed(w http.ResponseWriter, r *http.Request, page int, bodyToken string, bodyCreds providers.Credentials) {
	id := r.PathValue("id")
	feedID := strings.TrimSpace(r.PathValue("feed"))
	p, ok := s.registry.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "PROVIDER_NOT_FOUND", "未知书源")
		return
	}
	fp, ok := p.(providers.FeedProvider)
	if !ok {
		writeError(w, http.StatusBadRequest, "UNSUPPORTED", "该书源不支持推荐榜单")
		return
	}
	if feedID == "" {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "缺少榜单标识 feed")
		return
	}

	creds, err := s.resolveCredentials(r, id, bodyToken, bodyCreds)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_CREDENTIALS", err.Error())
		return
	}

	page = clampInt(defaultInt(page, 1), 1, 1000)
	res, err := fp.GetFeed(r.Context(), creds, feedID, page)
	if err != nil {
		mapProviderError(w, err)
		return
	}
	books := res.Books
	if books == nil {
		books = []providers.Book{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"provider":    p.ID(),
		"feed":        feedID,
		"books":       books,
		"page":        res.Page,
		"total_pages": res.TotalPages,
	})
}

func (s *Server) handleSimilarGET(w http.ResponseWriter, r *http.Request) {
	s.executeSimilar(w, r, "", nil)
}

func (s *Server) handleSimilarPOST(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CredentialToken string                `json:"credential_token"`
		Credentials     providers.Credentials `json:"credentials"`
	}
	if !decodeJSON(w, r, &body, true) {
		return
	}
	s.executeSimilar(w, r, body.CredentialToken, body.Credentials)
}

func (s *Server) executeSimilar(w http.ResponseWriter, r *http.Request, bodyToken string, bodyCreds providers.Credentials) {
	id := r.PathValue("id")
	ref := strings.TrimSpace(r.PathValue("ref"))
	p, ok := s.registry.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "PROVIDER_NOT_FOUND", "未知书源")
		return
	}
	sp, ok := p.(providers.SimilarBooksProvider)
	if !ok {
		writeError(w, http.StatusBadRequest, "UNSUPPORTED", "该书源不支持相似图书推荐")
		return
	}
	if ref == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REF", "缺少图书引用 ref")
		return
	}
	creds, err := s.resolveCredentials(r, id, bodyToken, bodyCreds)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_CREDENTIALS", err.Error())
		return
	}
	books, err := sp.GetSimilarBooks(r.Context(), creds, ref)
	if err != nil {
		mapProviderError(w, err)
		return
	}
	if books == nil {
		books = []providers.Book{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"provider":    p.ID(),
		"ref":         ref,
		"books":       books,
		"page":        1,
		"total_pages": 1,
	})
}
