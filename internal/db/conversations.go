package db

import (
	"database/sql"
	"time"

	"notes-mvp/internal/logger"
)

// Conversation represents a chat conversation
type Conversation struct {
	ID        int64
	Title     string
	Summary   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// StoredMessage represents a message stored in the database
type StoredMessage struct {
	ID             int64
	ConversationID int64
	Role           string
	Content        string
	ToolCallID     sql.NullString
	ToolName       sql.NullString
	ToolArgs       sql.NullString
	CreatedAt      time.Time
	ToolCalls      []StoredToolCall
}

// StoredToolCall represents a tool call stored in the database
type StoredToolCall struct {
	ID        int64
	MessageID int64
	CallID    string
	Name      string
	Arguments string
}

// ConversationStore handles conversation persistence
type ConversationStore struct {
	db *DB
}

// NewConversationStore creates a new conversation store
func NewConversationStore(db *DB) *ConversationStore {
	return &ConversationStore{db: db}
}

// Create creates a new conversation
func (s *ConversationStore) Create(title string) (*Conversation, error) {
	result, err := s.db.conn.Exec(
		"INSERT INTO conversations (title) VALUES (?)",
		title,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

// GetByID retrieves a conversation by ID
func (s *ConversationStore) GetByID(id int64) (*Conversation, error) {
	var conv Conversation
	err := s.db.conn.QueryRow(
		"SELECT id, title, summary, created_at, updated_at FROM conversations WHERE id = ?",
		id,
	).Scan(&conv.ID, &conv.Title, &conv.Summary, &conv.CreatedAt, &conv.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

// List returns all conversations ordered by most recent
func (s *ConversationStore) List() ([]Conversation, error) {
	rows, err := s.db.conn.Query(
		"SELECT id, title, summary, created_at, updated_at FROM conversations ORDER BY updated_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []Conversation
	for rows.Next() {
		var conv Conversation
		if err := rows.Scan(&conv.ID, &conv.Title, &conv.Summary, &conv.CreatedAt, &conv.UpdatedAt); err != nil {
			return nil, err
		}
		conversations = append(conversations, conv)
	}
	return conversations, rows.Err()
}

// UpdateSummary updates the summary of a conversation
func (s *ConversationStore) UpdateSummary(id int64, summary string) error {
	_, err := s.db.conn.Exec(
		"UPDATE conversations SET summary = ? WHERE id = ?",
		summary, id,
	)
	return err
}

// UpdateTitle updates the title of a conversation
func (s *ConversationStore) UpdateTitle(id int64, title string) error {
	_, err := s.db.conn.Exec(
		"UPDATE conversations SET title = ? WHERE id = ?",
		title, id,
	)
	return err
}

// Delete deletes a conversation and all its messages
func (s *ConversationStore) Delete(id int64) error {
	_, err := s.db.conn.Exec("DELETE FROM conversations WHERE id = ?", id)
	return err
}

// AddMessage adds a message to a conversation
func (s *ConversationStore) AddMessage(convID int64, role, content string, toolCallID, toolName, toolArgs *string) (*StoredMessage, error) {
	result, err := s.db.conn.Exec(
		`INSERT INTO messages (conversation_id, role, content, tool_call_id, tool_name, tool_args)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		convID, role, content, toolCallID, toolName, toolArgs,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// Touch conversation to update timestamp
	if _, err := s.db.conn.Exec("UPDATE conversations SET updated_at = CURRENT_TIMESTAMP WHERE id = ?", convID); err != nil {
		logger.Error("Failed to update conversation timestamp: %v", err)
	}

	return s.GetMessageByID(id)
}

// AddToolCall adds a tool call to a message
func (s *ConversationStore) AddToolCall(messageID int64, callID, name, arguments string) error {
	_, err := s.db.conn.Exec(
		"INSERT INTO tool_calls (message_id, call_id, name, arguments) VALUES (?, ?, ?, ?)",
		messageID, callID, name, arguments,
	)
	return err
}

// GetMessageByID retrieves a message by ID
func (s *ConversationStore) GetMessageByID(id int64) (*StoredMessage, error) {
	var msg StoredMessage
	err := s.db.conn.QueryRow(
		`SELECT id, conversation_id, role, content, tool_call_id, tool_name, tool_args, created_at
		 FROM messages WHERE id = ?`,
		id,
	).Scan(&msg.ID, &msg.ConversationID, &msg.Role, &msg.Content,
		&msg.ToolCallID, &msg.ToolName, &msg.ToolArgs, &msg.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Load tool calls
	msg.ToolCalls, err = s.getToolCalls(msg.ID)
	if err != nil {
		return nil, err
	}

	return &msg, nil
}

// GetMessages retrieves all messages for a conversation
func (s *ConversationStore) GetMessages(convID int64) ([]StoredMessage, error) {
	rows, err := s.db.conn.Query(
		`SELECT id, conversation_id, role, content, tool_call_id, tool_name, tool_args, created_at
		 FROM messages WHERE conversation_id = ? ORDER BY created_at ASC`,
		convID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []StoredMessage
	for rows.Next() {
		var msg StoredMessage
		if err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.Role, &msg.Content,
			&msg.ToolCallID, &msg.ToolName, &msg.ToolArgs, &msg.CreatedAt); err != nil {
			return nil, err
		}

		// Load tool calls for this message
		msg.ToolCalls, err = s.getToolCalls(msg.ID)
		if err != nil {
			return nil, err
		}

		messages = append(messages, msg)
	}
	return messages, rows.Err()
}

func (s *ConversationStore) getToolCalls(messageID int64) ([]StoredToolCall, error) {
	rows, err := s.db.conn.Query(
		"SELECT id, message_id, call_id, name, arguments FROM tool_calls WHERE message_id = ?",
		messageID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var calls []StoredToolCall
	for rows.Next() {
		var tc StoredToolCall
		if err := rows.Scan(&tc.ID, &tc.MessageID, &tc.CallID, &tc.Name, &tc.Arguments); err != nil {
			return nil, err
		}
		calls = append(calls, tc)
	}
	return calls, rows.Err()
}

// GetLatestConversation returns the most recent conversation
func (s *ConversationStore) GetLatestConversation() (*Conversation, error) {
	var conv Conversation
	err := s.db.conn.QueryRow(
		"SELECT id, title, summary, created_at, updated_at FROM conversations ORDER BY updated_at DESC LIMIT 1",
	).Scan(&conv.ID, &conv.Title, &conv.Summary, &conv.CreatedAt, &conv.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conv, nil
}
