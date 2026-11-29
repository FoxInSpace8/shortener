package handler

import (
	"net/http"

	"github.com/FoxInSpace8/shortener/internal/service"
	"github.com/FoxInSpace8/shortener/internal/worker"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc    *service.LinkService
	worker *worker.StatsWorker
}

func New(svc *service.LinkService, w *worker.StatsWorker) *Handler {
	return &Handler{svc: svc, worker: w}
}

type createReq struct {
	URL string `json:"url" binding:"required,url"`
}

func (h *Handler) Create(c *gin.Context) {
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	link, err := h.svc.Create(c.Request.Context(), req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}
	c.JSON(http.StatusCreated, link)
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")
	url, err := h.svc.Resolve(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	h.worker.Publish(code)
	c.Redirect(http.StatusFound, url)
}

func (h *Handler) Stats(c *gin.Context) {
	code := c.Param("code")
	st, err := h.svc.Stats(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, st)
}
