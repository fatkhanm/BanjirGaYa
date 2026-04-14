package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/banjirGaYa/backend/internal/services"
	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// Job store — in-memory, survives only for the process lifetime.
// ---------------------------------------------------------------------------

type jobStatus string

const (
	jobRunning jobStatus = "running"
	jobDone    jobStatus = "done"
	jobFailed  jobStatus = "failed"
)

type importJob struct {
	ID        string              `json:"job_id"`
	Status    jobStatus           `json:"status"`
	StartedAt time.Time           `json:"started_at"`
	FinishedAt *time.Time         `json:"finished_at,omitempty"`
	Results   []services.ImportResult `json:"results,omitempty"`
	Error     string              `json:"error,omitempty"`
}

type jobStore struct {
	mu   sync.RWMutex
	jobs map[string]*importJob
}

func (s *jobStore) create(id string) *importJob {
	job := &importJob{ID: id, Status: jobRunning, StartedAt: time.Now()}
	s.mu.Lock()
	s.jobs[id] = job
	s.mu.Unlock()
	return job
}

func (s *jobStore) get(id string) (*importJob, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	j, ok := s.jobs[id]
	return j, ok
}

func (s *jobStore) finish(id string, results []services.ImportResult, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	if !ok {
		return
	}
	now := time.Now()
	j.FinishedAt = &now
	j.Results = results
	if err != nil {
		j.Status = jobFailed
		j.Error = err.Error()
	} else {
		j.Status = jobDone
	}
}

// ---------------------------------------------------------------------------
// Handler
// ---------------------------------------------------------------------------

// InaRiskHandler exposes the InaRISK importer over HTTP.
type InaRiskHandler struct {
	importer *services.InaRiskImporter
	store    *jobStore
}

func NewInaRiskHandler(importer *services.InaRiskImporter) *InaRiskHandler {
	return &InaRiskHandler{
		importer: importer,
		store:    &jobStore{jobs: make(map[string]*importJob)},
	}
}

// ---------------------------------------------------------------------------
// POST /api/v1/inarisk/import
// ---------------------------------------------------------------------------

type importRequest struct {
	// RiskType filters to a single risk dimension. Empty = all four.
	RiskType string `json:"risk_type"` // bahaya | rentan | risiko | kapasitas

	// BBox overrides the default Jabodetabek bounding box.
	BBox *bboxInput `json:"bbox,omitempty"`
}

type bboxInput struct {
	MinLng float64 `json:"min_lng" binding:"required"`
	MinLat float64 `json:"min_lat" binding:"required"`
	MaxLng float64 `json:"max_lng" binding:"required"`
	MaxLat float64 `json:"max_lat" binding:"required"`
}

// StartImport godoc
//
//	POST /api/v1/inarisk/import
//	Launches an asynchronous InaRISK data import job.
//	Returns immediately with a job_id; poll GET /api/v1/inarisk/import/:job_id for status.
func (h *InaRiskHandler) StartImport(c *gin.Context) {
	var req importRequest
	if err := c.ShouldBindJSON(&req); err != nil && c.Request.ContentLength > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}

	bbox := services.JabodetabekBBox
	if req.BBox != nil {
		bbox = services.BBox{
			MinLng: req.BBox.MinLng,
			MinLat: req.BBox.MinLat,
			MaxLng: req.BBox.MaxLng,
			MaxLat: req.BBox.MaxLat,
		}
	}

	jobID := fmt.Sprintf("inarisk-%d", time.Now().UnixMilli())
	job := h.store.create(jobID)

	slog.Info("inarisk import job started",
		"job_id", jobID,
		"risk_type", req.RiskType,
		"bbox", fmt.Sprintf("%.4f,%.4f,%.4f,%.4f", bbox.MinLng, bbox.MinLat, bbox.MaxLng, bbox.MaxLat),
	)

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()

		results := h.importer.ImportAll(ctx, bbox)

		// Filter by risk_type if requested
		if req.RiskType != "" {
			filtered := make([]services.ImportResult, 0, 1)
			for _, r := range results {
				if r.RiskType == req.RiskType {
					filtered = append(filtered, r)
				}
			}
			results = filtered
		}

		// Surface first error (if any) as the job-level error
		var jobErr error
		for _, r := range results {
			if r.Error != nil {
				jobErr = r.Error
				break
			}
		}

		h.store.finish(job.ID, results, jobErr)
		slog.Info("inarisk import job finished", "job_id", jobID, "status", job.Status)
	}()

	c.JSON(http.StatusAccepted, gin.H{
		"job_id":     job.ID,
		"status":     job.Status,
		"started_at": job.StartedAt,
		"message":    "import started; poll GET /api/v1/inarisk/import/" + jobID + " for status",
	})
}

// ---------------------------------------------------------------------------
// GET /api/v1/inarisk/import/:job_id
// ---------------------------------------------------------------------------

// GetImportStatus returns the current state of an import job.
func (h *InaRiskHandler) GetImportStatus(c *gin.Context) {
	jobID := c.Param("job_id")
	job, ok := h.store.get(jobID)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found: " + jobID})
		return
	}
	c.JSON(http.StatusOK, job)
}
