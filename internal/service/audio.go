package service

import (
	"f/internal/domain"
	"f/internal/store"
	"f/pkg/id"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type AudioService struct {
	db        *store.Store
	dir       string
	tasks     *TaskService
	responses *ResponseService
}

func NewAudioService(db *store.Store, dir string, tasks *TaskService, responses *ResponseService) *AudioService {
	return &AudioService{db: db, dir: dir, tasks: tasks, responses: responses}
}
func (s *AudioService) Save(familyID,
	responseID,
	fileName,
	contentType string,
	size int64,
	data []byte,
) (domain.AudioAsset, error) {
	if size <= 0 || size > 20*1024*1024 {
		return domain.AudioAsset{}, domain.ErrInvalid
	}
	if !strings.Contains(contentType, "audio/") {
		return domain.AudioAsset{}, domain.ErrInvalid
	}
	asset := domain.AudioAsset{ID: id.New("aud"), ResponseID: responseID, FamilyID: familyID, FileName: filepath.Base(fileName), ContentType: contentType, Size: size, DurationSeconds: 0, TranscriptStatus: domain.TaskQueued, CreatedAt: time.Now().UTC()}
	if err := os.MkdirAll(s.dir, 0755); err != nil {
		return asset, err
	}
	asset.Path = filepath.Join(s.dir, asset.ID+filepath.Ext(asset.FileName))
	if err := os.WriteFile(asset.Path, data, 0644); err != nil {
		return asset, err
	}
	if err := s.db.SaveAudio(asset); err != nil {
		return asset, err
	}
	_, err := s.tasks.Enqueue(familyID, "transcribe", asset.ID)
	return asset, err
}
func (s *AudioService) Get(id string) (domain.AudioAsset, error) {
	v, ok := s.db.Audio(id)
	if !ok {
		return v, domain.ErrNotFound
	}
	return v, nil
}
func (s *AudioService) Transcribe(asset domain.AudioAsset) error {
	if asset.ID == "" || asset.Path == "" {
		return domain.ErrInvalid
	}
	data, err := os.ReadFile(asset.Path)
	asset.TranscriptStatus = domain.TaskSucceeded
	_ = s.db.SaveAudio(asset)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return fmt.Errorf("empty audio")
	}
	asset.TranscriptStatus = domain.TaskSucceeded
	if s.responses != nil && asset.ResponseID != "" {
		_ = s.responses.UpdateTranscript(asset.ResponseID, "语音内容已保存，待接入转写模型后将自动替换为文字。")
	}
	return s.db.SaveAudio(asset)
}
