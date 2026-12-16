package assistant

import (
	"database/sql"
	"errors"
	"fmt"

	"nas-go/api/pkg/database"
	queries "nas-go/api/pkg/database/queries/assistant"
)

type Repository struct {
	DbContext *database.DbContext
}

func NewRepository(dbContext *database.DbContext) *Repository {
	return &Repository{DbContext: dbContext}
}

func (r *Repository) CreateConversation(title string) (ConversationModel, error) {
	var model ConversationModel
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.InsertConversationQuery, title).Scan(
			&model.ID, &model.Title, &model.CreatedAt, &model.UpdatedAt,
		)
	})
	if err != nil {
		return model, fmt.Errorf("CreateConversation: %w", err)
	}
	return model, nil
}

func (r *Repository) ConversationExists(id int) (bool, error) {
	var exists bool
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.ConversationExistsQuery, id).Scan(&exists)
	})
	if err != nil {
		return false, fmt.Errorf("ConversationExists: %w", err)
	}
	return exists, nil
}

func (r *Repository) ListConversations() ([]ConversationModel, error) {
	conversations := []ConversationModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.ListConversationsQuery)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var model ConversationModel
			if err := rows.Scan(&model.ID, &model.Title, &model.CreatedAt, &model.UpdatedAt); err != nil {
				return err
			}
			conversations = append(conversations, model)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("ListConversations: %w", err)
	}
	return conversations, nil
}

func (r *Repository) TouchConversation(id int) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(queries.TouchConversationQuery, id)
		return err
	})
	if err != nil {
		return fmt.Errorf("TouchConversation: %w", err)
	}
	return nil
}

func (r *Repository) DeleteConversation(id int) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(queries.DeleteConversationQuery, id)
		return err
	})
	if err != nil {
		return fmt.Errorf("DeleteConversation: %w", err)
	}
	return nil
}

func (r *Repository) AddMessage(conversationID int, role, content, status string) (MessageModel, error) {
	var model MessageModel
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		return insertMessage(tx, conversationID, role, content, status, &model)
	})
	if err != nil {
		return model, fmt.Errorf("AddMessage: %w", err)
	}
	return model, nil
}

func (r *Repository) CompleteQuestion(conversationID, questionID int, answer string) (MessageModel, error) {
	var answerModel MessageModel
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		if err := insertMessage(tx, conversationID, RoleAssistant, answer, MessageStatusOK, &answerModel); err != nil {
			return err
		}
		_, err := tx.Exec(queries.UpdateMessageStatusQuery, questionID, MessageStatusOK)
		return err
	})
	if err != nil {
		return answerModel, fmt.Errorf("CompleteQuestion: %w", err)
	}
	return answerModel, nil
}

func (r *Repository) GetMessageInConversation(conversationID, messageID int) (MessageModel, bool, error) {
	var model MessageModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return scanMessage(tx.QueryRow(queries.GetMessageInConversationQuery, messageID, conversationID), &model)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return MessageModel{}, false, nil
	}
	if err != nil {
		return MessageModel{}, false, fmt.Errorf("GetMessageInConversation: %w", err)
	}
	return model, true, nil
}

func insertMessage(tx *sql.Tx, conversationID int, role, content, status string, model *MessageModel) error {
	return scanMessage(tx.QueryRow(queries.InsertMessageQuery, conversationID, role, content, status), model)
}

type messageRow interface {
	Scan(dest ...any) error
}

func scanMessage(row messageRow, model *MessageModel) error {
	return row.Scan(&model.ID, &model.ConversationID, &model.Role, &model.Content, &model.Status, &model.CreatedAt)
}

func (r *Repository) ListMessages(conversationID int) ([]MessageModel, error) {
	messages := []MessageModel{}
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(queries.ListMessagesQuery, conversationID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var model MessageModel
			if err := scanMessage(rows, &model); err != nil {
				return err
			}
			messages = append(messages, model)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("ListMessages: %w", err)
	}
	return messages, nil
}

func (r *Repository) GetProviderSession(conversationID int) (ProviderSessionModel, error) {
	var session ProviderSessionModel
	err := r.DbContext.QueryTx(func(tx *sql.Tx) error {
		return tx.QueryRow(queries.GetConversationProviderSessionQuery, conversationID).Scan(&session.SessionID, &session.Provider)
	})
	if err != nil {
		return ProviderSessionModel{}, fmt.Errorf("GetProviderSession: %w", err)
	}
	return session, nil
}

func (r *Repository) SetProviderSession(conversationID int, session ProviderSessionModel) error {
	err := r.DbContext.ExecTx(func(tx *sql.Tx) error {
		_, err := tx.Exec(queries.SetConversationProviderSessionQuery, conversationID, session.SessionID, session.Provider)
		return err
	})
	if err != nil {
		return fmt.Errorf("SetProviderSession: %w", err)
	}
	return nil
}
