package vault

import (
	"database/sql"
	"fmt"
	"time"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/vault"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(db *database.DbContext) *Repository {
	return &Repository{DbContext: db}
}

func (r *Repository) GetDbContext() *database.DbContext {
	return r.DbContext
}

func (r *Repository) GetConfig() (ConfigModel, error) {
	var config ConfigModel
	var pendingCreatedAt, confirmedAt sql.NullTime

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetConfigQuery).Scan(
			&config.TotpSecretCiphertext,
			&config.PendingTotpSecretCiphertext,
			&pendingCreatedAt,
			&confirmedAt,
			&config.LastUsedStep,
		)
	})
	if err != nil {
		return ConfigModel{}, fmt.Errorf("GetConfig: %w", err)
	}

	config.PendingCreatedAt = timePointerOf(pendingCreatedAt)
	config.ConfirmedAt = timePointerOf(confirmedAt)
	return config, nil
}

func timePointerOf(nullable sql.NullTime) *time.Time {
	if !nullable.Valid {
		return nil
	}
	return &nullable.Time
}

func (r *Repository) SavePendingSecret(secretCiphertext []byte, createdAt time.Time) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, execErr := tx.Exec(queries.SavePendingSecretQuery, secretCiphertext, createdAt)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("SavePendingSecret: %w", err)
	}
	return nil
}

func (r *Repository) ActivatePendingSecret(confirmedAt time.Time, usedStep int64, recoveryCodes []RecoveryCodeModel) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		result, execErr := tx.Exec(queries.ActivateSecretQuery, confirmedAt, usedStep)
		if execErr != nil {
			return execErr
		}
		affectedRows, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			return rowsErr
		}
		if affectedRows == 0 {
			return sql.ErrNoRows
		}
		return replaceRecoveryCodesIn(tx, recoveryCodes)
	})
	if err != nil {
		return fmt.Errorf("ActivatePendingSecret: %w", err)
	}
	return nil
}

func (r *Repository) AdvanceLastUsedStep(step int64) (bool, error) {
	var isAdvanced bool
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		result, execErr := tx.Exec(queries.AdvanceLastUsedStepQuery, step)
		if execErr != nil {
			return execErr
		}
		affectedRows, rowsErr := result.RowsAffected()
		isAdvanced = affectedRows > 0
		return rowsErr
	})
	if err != nil {
		return false, fmt.Errorf("AdvanceLastUsedStep: %w", err)
	}
	return isAdvanced, nil
}

func (r *Repository) ReplaceRecoveryCodes(recoveryCodes []RecoveryCodeModel) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		return replaceRecoveryCodesIn(tx, recoveryCodes)
	})
	if err != nil {
		return fmt.Errorf("ReplaceRecoveryCodes: %w", err)
	}
	return nil
}

func replaceRecoveryCodesIn(tx *sql.Tx, recoveryCodes []RecoveryCodeModel) error {
	if _, err := tx.Exec(queries.DeleteRecoveryCodesQuery); err != nil {
		return err
	}
	for _, recoveryCode := range recoveryCodes {
		if _, err := tx.Exec(queries.InsertRecoveryCodeQuery, recoveryCode.Salt, recoveryCode.CodeHash); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) ListUnusedRecoveryCodes() ([]RecoveryCodeModel, error) {
	var recoveryCodes []RecoveryCodeModel

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, queryErr := tx.Query(queries.ListUnusedRecoveryCodesQuery)
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		for rows.Next() {
			var recoveryCode RecoveryCodeModel
			if scanErr := rows.Scan(&recoveryCode.ID, &recoveryCode.Salt, &recoveryCode.CodeHash); scanErr != nil {
				return scanErr
			}
			recoveryCodes = append(recoveryCodes, recoveryCode)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("ListUnusedRecoveryCodes: %w", err)
	}
	return recoveryCodes, nil
}

func (r *Repository) MarkRecoveryCodeUsed(id int, usedAt time.Time) (bool, error) {
	var isMarked bool
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		result, execErr := tx.Exec(queries.MarkRecoveryCodeUsedQuery, id, usedAt)
		if execErr != nil {
			return execErr
		}
		affectedRows, rowsErr := result.RowsAffected()
		isMarked = affectedRows > 0
		return rowsErr
	})
	if err != nil {
		return false, fmt.Errorf("MarkRecoveryCodeUsed: %w", err)
	}
	return isMarked, nil
}

func scanItem(scan func(dest ...any) error) (ItemModel, error) {
	var item ItemModel
	err := scan(&item.ID, &item.ContentCiphertext, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func (r *Repository) InsertItem(contentCiphertext []byte, createdAt time.Time) (ItemModel, error) {
	var item ItemModel
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		var scanErr error
		item, scanErr = scanItem(tx.QueryRow(queries.InsertItemQuery, contentCiphertext, createdAt).Scan)
		return scanErr
	})
	if err != nil {
		return ItemModel{}, fmt.Errorf("InsertItem: %w", err)
	}
	return item, nil
}

func (r *Repository) GetItem(id int) (ItemModel, error) {
	var item ItemModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		var scanErr error
		item, scanErr = scanItem(tx.QueryRow(queries.GetItemQuery, id).Scan)
		return scanErr
	})
	if err != nil {
		return ItemModel{}, fmt.Errorf("GetItem: %w", err)
	}
	return item, nil
}

func (r *Repository) ListItems() ([]ItemModel, error) {
	var items []ItemModel

	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, queryErr := tx.Query(queries.ListItemsQuery)
		if queryErr != nil {
			return queryErr
		}
		defer rows.Close()

		for rows.Next() {
			item, scanErr := scanItem(rows.Scan)
			if scanErr != nil {
				return scanErr
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("ListItems: %w", err)
	}
	return items, nil
}

func (r *Repository) UpdateItem(id int, contentCiphertext []byte, updatedAt time.Time) (ItemModel, error) {
	var item ItemModel
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		var scanErr error
		item, scanErr = scanItem(tx.QueryRow(queries.UpdateItemQuery, id, contentCiphertext, updatedAt).Scan)
		return scanErr
	})
	if err != nil {
		return ItemModel{}, fmt.Errorf("UpdateItem: %w", err)
	}
	return item, nil
}

func (r *Repository) DeleteItem(id int) (bool, error) {
	var isDeleted bool
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		result, execErr := tx.Exec(queries.DeleteItemQuery, id)
		if execErr != nil {
			return execErr
		}
		affectedRows, rowsErr := result.RowsAffected()
		isDeleted = affectedRows > 0
		return rowsErr
	})
	if err != nil {
		return false, fmt.Errorf("DeleteItem: %w", err)
	}
	return isDeleted, nil
}
