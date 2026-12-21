package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"

	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/response"
)

// Entry represents a single audit log event.
type Entry struct {
	BusinessID string
	UserID     string
	Action     string
	EntityType string
	EntityID   string
	OldValue   any
	NewValue   any
	IPAddress  string
}

// AuditLogItem represents a single audit log entry returned by List.
type AuditLogItem struct {
	ID         string          `json:"id"`
	BusinessID string          `json:"business_id"`
	UserID     string          `json:"user_id"`
	UserName   string          `json:"user_name"`
	Action     string          `json:"action"`
	EntityType string          `json:"entity_type"`
	EntityID   *string         `json:"entity_id"`
	OldValue   json.RawMessage `json:"old_value"`
	NewValue   json.RawMessage `json:"new_value"`
	IPAddress  *string         `json:"ip_address"`
	CreatedAt  time.Time       `json:"created_at"`
}

// Service records and queries append-only audit logs.
type Service interface {
	Record(ctx context.Context, qtx db.DBTX, entry Entry) error
	List(ctx context.Context, businessID, action, entityType string, page, perPage int) ([]AuditLogItem, response.PaginationMeta, error)
}

type service struct {
	defaultDB *sql.DB
}

// NewService creates a new audit Service.
func NewService(defaultDB *sql.DB) Service {
	return &service{defaultDB: defaultDB}
}

func (s *service) Record(ctx context.Context, executor db.DBTX, entry Entry) error {
	if executor == nil {
		executor = s.defaultDB
	}
	queries := db.New(executor)

	var oldJSON, newJSON json.RawMessage
	if entry.OldValue != nil {
		b, err := json.Marshal(entry.OldValue)
		if err == nil {
			oldJSON = json.RawMessage(b)
		}
	}
	if entry.NewValue != nil {
		b, err := json.Marshal(entry.NewValue)
		if err == nil {
			newJSON = json.RawMessage(b)
		}
	}

	return queries.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ID:         uuid.NewString(),
		BusinessID: entry.BusinessID,
		UserID:     entry.UserID,
		Action:     entry.Action,
		EntityType: entry.EntityType,
		EntityID:   sql.NullString{String: entry.EntityID, Valid: entry.EntityID != ""},
		OldValue:   oldJSON,
		NewValue:   newJSON,
		IpAddress:  sql.NullString{String: entry.IPAddress, Valid: entry.IPAddress != ""},
		CreatedAt:  time.Now().UTC(),
	})
}

func (s *service) List(ctx context.Context, businessID, action, entityType string, page, perPage int) ([]AuditLogItem, response.PaginationMeta, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	offset := int32((page - 1) * perPage)

	var actionNull, entityNull sql.NullString
	if strings.TrimSpace(action) != "" {
		actionNull = sql.NullString{String: strings.TrimSpace(action), Valid: true}
	}
	if strings.TrimSpace(entityType) != "" {
		entityNull = sql.NullString{String: strings.TrimSpace(entityType), Valid: true}
	}

	queries := db.New(s.defaultDB)
	total, err := queries.CountAuditLogsByBusiness(ctx, db.CountAuditLogsByBusinessParams{
		BusinessID: businessID,
		Action:     actionNull,
		EntityType: entityNull,
	})
	if err != nil {
		return nil, response.PaginationMeta{}, apperrors.InternalError(err)
	}

	rows, err := queries.ListAuditLogsByBusiness(ctx, db.ListAuditLogsByBusinessParams{
		BusinessID: businessID,
		Action:     actionNull,
		EntityType: entityNull,
		Limit:      int32(perPage),
		Offset:     offset,
	})
	if err != nil {
		return nil, response.PaginationMeta{}, apperrors.InternalError(err)
	}

	items := make([]AuditLogItem, 0, len(rows))
	for _, r := range rows {
		var entityIDPtr, ipPtr *string
		if r.EntityID.Valid {
			v := r.EntityID.String
			entityIDPtr = &v
		}
		if r.IpAddress.Valid {
			v := r.IpAddress.String
			ipPtr = &v
		}
		items = append(items, AuditLogItem{
			ID:         r.ID,
			BusinessID: r.BusinessID,
			UserID:     r.UserID,
			UserName:   r.UserName,
			Action:     r.Action,
			EntityType: r.EntityType,
			EntityID:   entityIDPtr,
			OldValue:   toRawJSON(r.OldValue),
			NewValue:   toRawJSON(r.NewValue),
			IPAddress:  ipPtr,
			CreatedAt:  r.CreatedAt,
		})
	}

	totalPages := (total + int64(perPage) - 1) / int64(perPage)
	if totalPages < 1 {
		totalPages = 1
	}

	return items, response.PaginationMeta{
		Page:       page,
		Limit:      perPage,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func toRawJSON(v interface{}) json.RawMessage {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case []byte:
		if len(val) == 0 {
			return nil
		}
		return json.RawMessage(val)
	case string:
		if val == "" {
			return nil
		}
		return json.RawMessage(val)
	default:
		return nil
	}
}
