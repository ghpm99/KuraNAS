package assistant

import (
	"context"
	"nas-go/api/pkg/ai"
	"nas-go/api/pkg/ai/prompts"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/servertime"
	"strings"
	"time"
)

const (
	// maxHistoryMessages caps how many turns are sent to the model, keeping the
	// prompt (and therefore the local-model cost) bounded on long conversations.
	maxHistoryMessages = 20
	// maxResponseTokens bounds the reply length.
	maxResponseTokens = 800
	// chatTemperature favours natural conversation over deterministic output.
	chatTemperature = 0.7
	// chatTimeout is the budget for a single reply.
	chatTimeout = 2 * time.Minute
	// maxTitleLength caps the auto-generated conversation title.
	maxTitleLength = 60
)

type Service struct {
	AIService  ai.ServiceInterface
	Repository RepositoryInterface
	Agent      AgentInterface
}

func NewService(aiService ai.ServiceInterface, repository RepositoryInterface, agent AgentInterface) ServiceInterface {
	return &Service{AIService: aiService, Repository: repository, Agent: agent}
}

const resumableSessionProvider = "claude_cli"

// generationInput is the resolved material needed to produce a reply.
type generationInput struct {
	systemPrompt string
	prompt       string
	message      string
	sessionID    string
}

func (gen generationInput) request(function string, temperature float64) ai.Request {
	return ai.Request{
		TaskType:      ai.TaskGeneration,
		Function:      function,
		SystemPrompt:  gen.systemPrompt,
		Prompt:        gen.prompt,
		MaxTokens:     maxResponseTokens,
		Temperature:   temperature,
		SessionID:     gen.sessionID,
		LatestMessage: gen.message,
	}
}

// pendingTurn is a stored user question awaiting its answer.
type pendingTurn struct {
	conversationID int
	questionID     int
	generation     generationInput
}

func (s *Service) Chat(input ChatRequestDto) (ChatResponseDto, error) {
	turn, err := s.prepare(input)
	if err != nil {
		return ChatResponseDto{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), chatTimeout)
	defer cancel()

	resp, err := s.generate(ctx, turn.generation, func(string) error { return nil })
	if err != nil {
		return ChatResponseDto{}, newFailedQuestionError(turn, err)
	}

	return s.completeTurn(turn, resp)
}

func (s *Service) ChatStream(input ChatRequestDto, onDelta DeltaFunc) (ChatResponseDto, error) {
	turn, err := s.prepare(input)
	if err != nil {
		return ChatResponseDto{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), chatTimeout)
	defer cancel()

	resp, err := s.generate(ctx, turn.generation, func(chunk string) error { return onDelta(chunk) })
	if err != nil {
		return ChatResponseDto{}, newFailedQuestionError(turn, err)
	}

	return s.completeTurn(turn, resp)
}

// generate produces the reply, routing through the tool-calling agent when the
// message matches a tool and otherwise streaming directly from the AI service.
// onDelta receives the streamed answer; callers that do not stream pass a no-op.
func (s *Service) generate(ctx context.Context, gen generationInput, onDelta ai.StreamFunc) (ai.Response, error) {
	if s.Agent != nil && s.Agent.HasToolsFor(gen.message) {
		return s.Agent.Generate(ctx, gen.request(ai.FunctionAssistantAgent, chatTemperature), gen.message, onDelta)
	}

	req := gen.request(ai.FunctionAssistantChat, chatTemperature)

	if streamer, ok := s.AIService.(ai.StreamingServiceInterface); ok {
		return streamer.ExecuteStream(ctx, req, onDelta)
	}

	resp, err := s.AIService.Execute(ctx, req)
	if err != nil {
		return ai.Response{}, err
	}
	if resp.Content != "" {
		if cbErr := onDelta(resp.Content); cbErr != nil {
			return ai.Response{}, cbErr
		}
	}
	return resp, nil
}

func (s *Service) ListConversations() ([]ConversationDto, error) {
	models, err := s.Repository.ListConversations()
	if err != nil {
		return nil, err
	}
	dtos := make([]ConversationDto, 0, len(models))
	for _, model := range models {
		dtos = append(dtos, toConversationDto(model))
	}
	return dtos, nil
}

func (s *Service) GetMessages(conversationID int) ([]MessageDto, error) {
	exists, err := s.Repository.ConversationExists(conversationID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrConversationNotFound
	}

	models, err := s.Repository.ListMessages(conversationID)
	if err != nil {
		return nil, err
	}
	dtos := make([]MessageDto, 0, len(models))
	for _, model := range models {
		dtos = append(dtos, toMessageDto(model))
	}
	return dtos, nil
}

func (s *Service) DeleteConversation(conversationID int) error {
	exists, err := s.Repository.ConversationExists(conversationID)
	if err != nil {
		return err
	}
	if !exists {
		return ErrConversationNotFound
	}
	return s.Repository.DeleteConversation(conversationID)
}

// prepare validates the input, resolves (or creates) the conversation, and
// persists the user question as failed until it is answered (or re-uses the
// failed question being retried). It builds the AI request from the stored
// history plus that turn. It is shared by the streaming and non-streaming paths.
func (s *Service) prepare(input ChatRequestDto) (pendingTurn, error) {
	if s.AIService == nil {
		return pendingTurn{}, ai.ErrServiceUnavailable
	}
	if input.RetryMessageID > 0 {
		return s.prepareRetry(input)
	}
	return s.prepareNewQuestion(input)
}

func (s *Service) prepareNewQuestion(input ChatRequestDto) (pendingTurn, error) {
	message := strings.TrimSpace(input.Message)
	if message == "" {
		return pendingTurn{}, ErrInvalidConversation
	}

	conversationID, err := s.resolveConversation(input.ConversationID, message)
	if err != nil {
		return pendingTurn{}, err
	}

	prior, err := s.Repository.ListMessages(conversationID)
	if err != nil {
		return pendingTurn{}, err
	}

	question, err := s.Repository.AddMessage(conversationID, RoleUser, message, MessageStatusFailed)
	if err != nil {
		return pendingTurn{}, err
	}

	return buildPendingTurn(conversationID, question.ID, prior, message, s.resumableSessionID(conversationID)), nil
}

func (s *Service) prepareRetry(input ChatRequestDto) (pendingTurn, error) {
	if input.ConversationID <= 0 {
		return pendingTurn{}, ErrInvalidRetry
	}
	exists, err := s.Repository.ConversationExists(input.ConversationID)
	if err != nil {
		return pendingTurn{}, err
	}
	if !exists {
		return pendingTurn{}, ErrConversationNotFound
	}

	question, found, err := s.Repository.GetMessageInConversation(input.ConversationID, input.RetryMessageID)
	if err != nil {
		return pendingTurn{}, err
	}
	if !found || question.Role != RoleUser || question.Status != MessageStatusFailed {
		return pendingTurn{}, ErrInvalidRetry
	}

	stored, err := s.Repository.ListMessages(input.ConversationID)
	if err != nil {
		return pendingTurn{}, err
	}
	if len(stored) == 0 || stored[len(stored)-1].ID != question.ID {
		return pendingTurn{}, ErrInvalidRetry
	}

	return buildPendingTurn(input.ConversationID, question.ID, stored[:len(stored)-1], question.Content, s.resumableSessionID(input.ConversationID)), nil
}

func (s *Service) resumableSessionID(conversationID int) string {
	session, err := s.Repository.GetProviderSession(conversationID)
	if err != nil {
		applog.Warn("assistant: provider session unavailable, using transcript", "conversation_id", conversationID, "error", err.Error())
		return ""
	}
	if session.Provider != resumableSessionProvider {
		return ""
	}
	return session.SessionID
}

func (s *Service) rememberProviderSession(conversationID int, resp ai.Response) {
	session := ProviderSessionModel{SessionID: resp.SessionID}
	if resp.SessionID != "" {
		session.Provider = resp.Provider
	}
	if err := s.Repository.SetProviderSession(conversationID, session); err != nil {
		applog.Warn("assistant: storing provider session failed", "conversation_id", conversationID, "error", err.Error())
	}
}

func buildPendingTurn(conversationID, questionID int, prior []MessageModel, message string, sessionID string) pendingTurn {
	history := capHistory(append(toChatMessages(answeredMessages(prior)), ChatMessageDto{Role: RoleUser, Content: message}))
	return pendingTurn{
		conversationID: conversationID,
		questionID:     questionID,
		generation: generationInput{
			systemPrompt: prompts.AssistantChatSystemPrompt(),
			prompt:       buildPrompt(history),
			message:      message,
			sessionID:    sessionID,
		},
	}
}

func answeredMessages(models []MessageModel) []MessageModel {
	answered := make([]MessageModel, 0, len(models))
	for _, model := range models {
		if model.Status != MessageStatusFailed {
			answered = append(answered, model)
		}
	}
	return answered
}

func (s *Service) resolveConversation(conversationID int, firstMessage string) (int, error) {
	if conversationID > 0 {
		exists, err := s.Repository.ConversationExists(conversationID)
		if err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrConversationNotFound
		}
		return conversationID, nil
	}

	conversation, err := s.Repository.CreateConversation(makeTitle(firstMessage))
	if err != nil {
		return 0, err
	}
	return conversation.ID, nil
}

func (s *Service) completeTurn(turn pendingTurn, resp ai.Response) (ChatResponseDto, error) {
	response, err := s.finalize(turn, resp)
	if err != nil {
		return ChatResponseDto{}, newFailedQuestionError(turn, err)
	}
	return response, nil
}

func (s *Service) finalize(turn pendingTurn, resp ai.Response) (ChatResponseDto, error) {
	content := strings.TrimSpace(resp.Content)
	if content == "" {
		return ChatResponseDto{}, ErrEmptyResponse
	}

	if _, err := s.Repository.CompleteQuestion(turn.conversationID, turn.questionID, content); err != nil {
		return ChatResponseDto{}, err
	}
	if err := s.Repository.TouchConversation(turn.conversationID); err != nil {
		return ChatResponseDto{}, err
	}
	s.rememberProviderSession(turn.conversationID, resp)

	return ChatResponseDto{
		ConversationID: turn.conversationID,
		Message:        ChatMessageDto{Role: RoleAssistant, Content: content},
		Model:          resp.Model,
		Provider:       resp.Provider,
	}, nil
}

// capHistory keeps only the most recent maxHistoryMessages so the prompt stays
// bounded on long conversations.
func capHistory(messages []ChatMessageDto) []ChatMessageDto {
	if len(messages) > maxHistoryMessages {
		return messages[len(messages)-maxHistoryMessages:]
	}
	return messages
}

// buildPrompt flattens the conversation into a transcript the model continues as
// the assistant. The single-string shape fits the current ai.Request contract;
// multi-turn tool calling comes in a later iteration.
func buildPrompt(messages []ChatMessageDto) string {
	var b strings.Builder
	for _, m := range messages {
		label := "Usuário"
		if m.Role == RoleAssistant {
			label = "Assistente"
		}
		b.WriteString(label)
		b.WriteString(": ")
		b.WriteString(m.Content)
		b.WriteString("\n")
	}
	b.WriteString("Assistente:")
	return b.String()
}

func makeTitle(message string) string {
	title := strings.TrimSpace(strings.SplitN(message, "\n", 2)[0])
	runes := []rune(title)
	if len(runes) > maxTitleLength {
		return strings.TrimSpace(string(runes[:maxTitleLength])) + "…"
	}
	return title
}

func toChatMessages(models []MessageModel) []ChatMessageDto {
	out := make([]ChatMessageDto, 0, len(models))
	for _, m := range models {
		out = append(out, ChatMessageDto{Role: m.Role, Content: m.Content})
	}
	return out
}

func toConversationDto(model ConversationModel) ConversationDto {
	return ConversationDto{
		ID:        model.ID,
		Title:     model.Title,
		CreatedAt: servertime.AsServerWallClock(model.CreatedAt).Format(time.RFC3339),
		UpdatedAt: servertime.AsServerWallClock(model.UpdatedAt).Format(time.RFC3339),
	}
}

func toMessageDto(model MessageModel) MessageDto {
	return MessageDto{
		ID:        model.ID,
		Role:      model.Role,
		Content:   model.Content,
		Status:    model.Status,
		CreatedAt: servertime.AsServerWallClock(model.CreatedAt).Format(time.RFC3339),
	}
}
