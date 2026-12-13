package api

import (
	"net/http"
	"strings"

	"problemlog/internal/store"
)

func (s *Server) listTags(w http.ResponseWriter, r *http.Request) {
	tags, err := s.store.ListTags(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tags)
}

type createTagRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *Server) createTag(w http.ResponseWriter, r *http.Request) {
	var req createTagRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	name, msg := normalizeTagName(req.Name)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	desc := strings.TrimSpace(req.Description)
	if len(desc) > 200 {
		writeError(w, http.StatusBadRequest, "description must be at most 200 characters")
		return
	}

	t, err := s.store.CreateTag(r.Context(), store.NewTag{Name: name, Description: desc})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) getTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	t, err := s.store.GetTag(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

type patchTagRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

func (s *Server) patchTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	var req patchTagRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Name == nil && req.Description == nil {
		writeError(w, http.StatusBadRequest, "send at least one field: name, description")
		return
	}

	var patch store.TagPatch
	if req.Name != nil {
		name, msg := normalizeTagName(*req.Name)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		patch.Name = &name
	}
	if req.Description != nil {
		d := strings.TrimSpace(*req.Description)
		if len(d) > 200 {
			writeError(w, http.StatusBadRequest, "description must be at most 200 characters")
			return
		}
		patch.Description = &d
	}

	t, err := s.store.UpdateTag(r.Context(), id, patch)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) deleteTag(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	if err := s.store.DeleteTag(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listTagProblems(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	f, ok := parseProblemFilter(w, r.URL.Query())
	if !ok {
		return
	}
	problems, err := s.store.ListTagProblems(r.Context(), currentUser(r), id, f)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, problems)
}

func (s *Server) listProblemTags(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	tags, err := s.store.ListProblemTags(r.Context(), currentUser(r), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tags)
}

func (s *Server) attachTag(w http.ResponseWriter, r *http.Request) {
	problemID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	tagID, ok := pathID(w, r, "tagId")
	if !ok {
		return
	}
	p, err := s.store.AttachTag(r.Context(), currentUser(r), problemID, tagID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) detachTag(w http.ResponseWriter, r *http.Request) {
	problemID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	tagID, ok := pathID(w, r, "tagId")
	if !ok {
		return
	}
	if err := s.store.DetachTag(r.Context(), currentUser(r), problemID, tagID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
