package api

import (
	"f/internal/domain"
	"io"
	"net/http"
	"strings"
)

type responseRequest = struct {
	MemberID string `json:"member_id"`
	Text     string `json:"text"`
}

var listResponses apiAction

func init() {
	listResponses = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		topicID := pathID(r.URL.Path, "/api/v1/topics/")
		topicID = strings.TrimSuffix(topicID, "/responses")
		items, err := a.answers.List(id, topicID)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"responses",
			items,
		)
	}
}

var submitResponse apiAction

func init() {
	submitResponse = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		topicID := pathID(r.URL.Path, "/api/v1/topics/")
		topicID = strings.TrimSuffix(topicID, "/responses")
		var req responseRequest
		if err := decode(r, &req); err != nil {
			a.fail(w, err)
			return
		}
		out, err := a.answers.Submit(id, topicID, req.MemberID, req.Text)
		if err != nil {
			a.fail(w, err)
			return
		}
		a.metrics.Response()
		_, _ = a.eventsSvc.Append(id, "", "response.confirmed", "response", out.ID, map[string]string{"topic_id": topicID, "member_id": req.MemberID})
		a.writeField(
			w,
			http.StatusCreated,
			"response",
			out,
		)
	}
}

var uploadAudio apiAction

func init() {
	uploadAudio = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		topicID := pathID(r.URL.Path, "/api/v1/topics/")
		topicID = strings.TrimSuffix(topicID, "/audio")
		memberID := strings.TrimSpace(r.FormValue("member_id"))
		if memberID == "" {
			a.fail(w, domain.ErrInvalid)
			return
		}
		response, err := a.answers.PrepareAudio(id, topicID, memberID)
		if err != nil {
			a.fail(w, err)
			return
		}
		if err := r.ParseMultipartForm(22 * 1024 * 1024); err != nil {
			a.fail(w, err)
			return
		}
		file, header, err := r.FormFile("audio")
		if err != nil {
			a.fail(w, err)
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			a.fail(w, err)
			return
		}
		filename := strings.TrimSpace(header.Filename)
		if filename == "" {
			a.fail(w, domain.ErrInvalid)
			return
		}
		asset, err := a.audio.Save(id, response.ID, filename, header.Header.Get("Content-Type"), int64(len(data)), data)
		if err != nil {
			a.fail(w, err)
			return
		}
		_, _ = a.answers.AttachAudio(response, asset)
		_, _ = a.eventsSvc.Append(id, "", "response.audio_uploaded", "response", response.ID, map[string]string{"topic_id": topicID, "audio_id": asset.ID})
		a.write(w, http.StatusCreated, map[string]any{"audio": asset, "response": response, "status": domain.TaskQueued})
	}
}

var withdrawResponse apiAction

func init() {
	withdrawResponse = func(
		a *API,
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, ok := a.requireFamily(
			w,
			r,
		)
		if !ok {
			return
		}
		responseID := pathID(r.URL.Path, "/api/v1/responses/")
		if err := a.answers.Withdraw(id, responseID); err != nil {
			a.fail(w, err)
			return
		}
		a.writeField(
			w,
			http.StatusOK,
			"withdrawn",
			true,
		)
	}
}
