package authorization

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/logger"
	"business-management-saas/backend/pkg/middleware"
)

// ResolveStore validates and returns the target store for operational requests (POS, Inventory, Purchase).
// For OWNER, any store in the business is allowed (defaults to primary store if requestedStoreID is empty).
// For CASHIER, user_store_access is strictly enforced.
func ResolveStore(
	ctx context.Context,
	executor db.DBTX,
	businessID, userID, roleName, requestedStoreID string,
	requireActive bool,
) (db.Store, error) {
	q := db.New(executor)
	reqID := strings.TrimSpace(requestedStoreID)

	var store db.Store
	var err error

	if reqID == "" {
		if roleName == RoleOwner || roleName == RoleFinance {
			store, err = q.GetPrimaryStoreByBusinessID(ctx, businessID)
		} else {
			stores, listErr := q.ListStoresForUser(ctx, db.ListStoresForUserParams{
				BusinessID: businessID,
				UserID:     userID,
			})
			if listErr != nil {
				return db.Store{}, apperrors.InternalError(listErr)
			}
			for _, st := range stores {
				if st.Status == "ACTIVE" {
					store = st
					break
				}
			}
			if store.ID == "" && len(stores) > 0 {
				store = stores[0]
			}
			if store.ID == "" {
				return db.Store{}, apperrors.New(403, "STORE_ACCESS_DENIED", "No store assigned to this user")
			}
		}
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return db.Store{}, apperrors.NotFound("Primary store not found")
			}
			return db.Store{}, apperrors.InternalError(err)
		}
	} else {
		store, err = q.GetStoreByIDAndBusiness(ctx, db.GetStoreByIDAndBusinessParams{
			ID:         reqID,
			BusinessID: businessID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return db.Store{}, apperrors.NotFound("Store not found in this business")
			}
			return db.Store{}, apperrors.InternalError(err)
		}
		if roleName != RoleOwner && roleName != RoleFinance {
			cnt, err := q.HasUserStoreAccess(ctx, db.HasUserStoreAccessParams{
				BusinessID: businessID,
				UserID:     userID,
				StoreID:    store.ID,
			})
			if err != nil {
				return db.Store{}, apperrors.InternalError(err)
			}
			if cnt == 0 {
				logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
					EventType:   logger.EventAccessDenied,
					ActorUserID: userID,
					BusinessID:  businessID,
					RequestID:   middleware.GetRequestID(ctx),
					Outcome:     "DENIED",
					Reason:      "STORE_ACCESS_DENIED",
				})
				return db.Store{}, apperrors.New(403, "STORE_ACCESS_DENIED", "You do not have access to this store")
			}
		}
	}

	if requireActive && store.Status != "ACTIVE" {
		return db.Store{}, apperrors.New(422, "STORE_INACTIVE", "Selected store is inactive and cannot accept transactions")
	}

	return store, nil
}

// ResolveOptionalStoreFilter resolves a store filter for list/report endpoints.
// OWNER with empty/ALL requestedStoreID gets sql.NullString{} (all stores).
// CASHIER is always scoped to an authorized store.
func ResolveOptionalStoreFilter(
	ctx context.Context,
	executor db.DBTX,
	businessID, userID, roleName, requestedStoreID string,
) (sql.NullString, error) {
	reqID := strings.TrimSpace(requestedStoreID)
	if (reqID == "" || strings.EqualFold(reqID, "ALL")) && (roleName == RoleOwner || roleName == RoleFinance) {
		return sql.NullString{}, nil
	}
	st, err := ResolveStore(ctx, executor, businessID, userID, roleName, reqID, false)
	if err != nil {
		return sql.NullString{}, err
	}
	return sql.NullString{String: st.ID, Valid: true}, nil
}
