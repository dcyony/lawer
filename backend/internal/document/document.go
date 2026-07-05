package document

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"law-project/backend/internal/access"
	"law-project/backend/internal/audit"
	"law-project/backend/internal/models"
	"law-project/backend/pkg/apperr"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var allowedExtensions = map[string]struct{}{
	".pdf": {}, ".doc": {}, ".docx": {}, ".xls": {}, ".xlsx": {},
	".jpg": {}, ".jpeg": {}, ".png": {}, ".txt": {},
}

type Service struct {
	db         *gorm.DB
	audit      *audit.Service
	uploadDir  string
	maxSizeMB  int64
}

func NewService(db *gorm.DB, auditService *audit.Service, uploadDir string, maxSizeMB int64) *Service {
	if maxSizeMB <= 0 {
		maxSizeMB = 50
	}
	return &Service{db: db, audit: auditService, uploadDir: uploadDir, maxSizeMB: maxSizeMB}
}

type Item struct {
	ID           int64  `json:"id"`
	CaseID       int64  `json:"case_id"`
	Title        string `json:"title"`
	DocumentType string `json:"document_type"`
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	SizeBytes    int64  `json:"size_bytes"`
	SHA256       string `json:"sha256"`
	CreatedAt    string `json:"created_at"`
}

func (s *Service) List(caseID, userID int64, roles []string, docType, keyword string) ([]Item, error) {
	if err := access.EnsureCaseAccess(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	query := s.db.Where("case_id = ?", caseID)
	if docType != "" {
		query = query.Where("document_type = ?", docType)
	}
	if keyword != "" {
		kw := "%" + strings.TrimSpace(keyword) + "%"
		query = query.Where("title ilike ? or original_name ilike ?", kw, kw)
	}
	var docs []models.Document
	if err := query.Order("created_at desc").Find(&docs).Error; err != nil {
		return nil, err
	}
	return toItems(docs), nil
}

func (s *Service) Upload(c *gin.Context, caseID, userID int64, roles []string, title, docType string, file *multipart.FileHeader) (*Item, error) {
	if err := access.EnsureCaseWrite(s.db, caseID, userID, roles); err != nil {
		return nil, err
	}
	if file == nil {
		return nil, apperr.ErrBadRequest
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if _, ok := allowedExtensions[ext]; !ok {
		return nil, apperr.ErrBadRequest
	}
	maxBytes := s.maxSizeMB * 1024 * 1024
	if file.Size > maxBytes {
		return nil, apperr.ErrBadRequest
	}

	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	hasher := sha256.New()
	reader := io.TeeReader(src, hasher)
	caseDir := filepath.Join(s.uploadDir, fmt.Sprintf("case_%d", caseID))
	if err := os.MkdirAll(caseDir, 0o755); err != nil {
		return nil, err
	}
	storageName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(file.Filename))
	storagePath := filepath.Join(caseDir, storageName)
	dst, err := os.Create(storagePath)
	if err != nil {
		return nil, err
	}
	written, err := io.Copy(dst, reader)
	dst.Close()
	if err != nil {
		os.Remove(storagePath)
		return nil, err
	}
	sum := hex.EncodeToString(hasher.Sum(nil))

	if title == "" {
		title = file.Filename
	}
	if docType == "" {
		docType = "other"
	}

	doc := models.Document{
		CaseID: caseID, Title: title, DocumentType: docType, OriginalName: file.Filename,
		StoragePath: storagePath, MimeType: file.Header.Get("Content-Type"), SizeBytes: written,
		SHA256: sum, UploadedBy: userID,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&doc).Error; err != nil {
			return err
		}
		event := models.CaseEvent{
			CaseID: caseID, EventType: "document.upload", Title: "上传文档：" + title,
			Content: strPtr(file.Filename), OccurredAt: time.Now(), CreatedBy: userID,
		}
		return tx.Create(&event).Error
	})
	if err != nil {
		os.Remove(storagePath)
		return nil, err
	}

	rid := doc.ID
	if err := s.audit.Log(c, &userID, "document.upload", "document", &rid, map[string]any{"filename": file.Filename}); err != nil {
		return nil, err
	}
	item := toItem(doc)
	return &item, nil
}

func (s *Service) Download(c *gin.Context, id, userID int64, roles []string) (string, string, error) {
	doc, err := s.load(id)
	if err != nil {
		return "", "", err
	}
	if err := access.EnsureCaseAccess(s.db, doc.CaseID, userID, roles); err != nil {
		return "", "", err
	}
	if err := s.db.Model(&doc).UpdateColumn("downloaded_count", gorm.Expr("downloaded_count + 1")).Error; err != nil {
		return "", "", err
	}
	rid := doc.ID
	if err := s.audit.Log(c, &userID, "document.download", "document", &rid, nil); err != nil {
		return "", "", err
	}
	return doc.StoragePath, doc.OriginalName, nil
}

func (s *Service) Delete(c *gin.Context, id, userID int64, roles []string) error {
	doc, err := s.load(id)
	if err != nil {
		return err
	}
	if err := access.EnsureCaseWrite(s.db, doc.CaseID, userID, roles); err != nil {
		return err
	}
	if err := s.db.Delete(&doc).Error; err != nil {
		return err
	}
	rid := id
	return s.audit.Log(c, &userID, "document.delete", "document", &rid, nil)
}

func (s *Service) load(id int64) (models.Document, error) {
	var doc models.Document
	if err := s.db.First(&doc, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return doc, apperr.ErrNotFound
		}
		return doc, err
	}
	return doc, nil
}

func toItems(docs []models.Document) []Item {
	items := make([]Item, 0, len(docs))
	for _, d := range docs {
		items = append(items, toItem(d))
	}
	return items
}

func toItem(d models.Document) Item {
	return Item{
		ID: d.ID, CaseID: d.CaseID, Title: d.Title, DocumentType: d.DocumentType,
		OriginalName: d.OriginalName, MimeType: d.MimeType, SizeBytes: d.SizeBytes,
		SHA256: d.SHA256, CreatedAt: d.CreatedAt.Format(time.RFC3339),
	}
}

func strPtr(v string) *string { return &v }

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) List(c *gin.Context) {
	caseID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	result, err := h.service.List(caseID, uid(c), roles(c), c.Query("document_type"), c.Query("keyword"))
	if err != nil {
		handle(c, err)
		return
	}
	ok(c, result)
}

func (h *Handler) Upload(c *gin.Context) {
	caseID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	file, err := c.FormFile("file")
	if err != nil {
		bad(c)
		return
	}
	result, err := h.service.Upload(c, caseID, uid(c), roles(c), c.PostForm("title"), c.PostForm("document_type"), file)
	if err != nil {
		handle(c, err)
		return
	}
	ok(c, result)
}

func (h *Handler) Download(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	path, name, err := h.service.Download(c, id, uid(c), roles(c))
	if err != nil {
		handle(c, err)
		return
	}
	c.FileAttachment(path, name)
}

func (h *Handler) Delete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.service.Delete(c, id, uid(c), roles(c)); err != nil {
		handle(c, err)
		return
	}
	ok(c, gin.H{"status": "ok"})
}
