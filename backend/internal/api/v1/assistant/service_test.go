package assistant

import (
	"context"
	"errors"
	"nas-go/api/pkg/ai"
	"strings"
	"testing"
	"time"
)

// --- AI fakes ---

type fakeAIService struct {
	resp   ai.Response
	err    error
	gotReq ai.Request
}

func (f *fakeAIService) Execute(ctx context.Context, req ai.Request) (ai.Response, error) {
	f.gotReq = req
	return f.resp, f.err
}

type streamingFakeAIService struct {
	deltas []string
	resp   ai.Response
	err    error
}

func (f *streamingFakeAIService) Execute(ctx context.Context, req ai.Request) (ai.Response, error) {
	return f.resp, f.err
}

func (f *streamingFakeAIService) ExecuteStream(ctx context.Context, req ai.Request, onChunk ai.StreamFunc) (ai.Response, error) {
	for _, delta := range f.deltas {
		if err := onChunk(delta); err != nil {
			return ai.Response{}, err
		}
	}
	return f.resp, f.err
}

type fakeAgent struct {
	hasTools   bool
	resp       ai.Response
	err        error
	deltas     []string
	gotMessage string
	gotRequest ai.Request
}

func (a *fakeAgent) HasToolsFor(message string) bool {
	a.gotMessage = message
	return a.hasTools
}

func (a *fakeAgent) Generate(ctx context.Context, request ai.Request, message string, onDelta ai.StreamFunc) (ai.Response, error) {
	a.gotRequest = request
	for _, d := range a.deltas {
		if err := onDelta(d); err != nil {
			return ai.Response{}, err
		}
	}
	return a.resp, a.err
}

// --- in-memory repository ---

type fakeRepository struct {
	conversations map[int]ConversationModel
	messages      map[int][]MessageModel
	nextConvID    int
	nextMsgID     int

	createErr   error
	existsErr   error
	listConvErr error
	listMsgErr  error
	addErr      error
	touchErr    error
	deleteErr   error

	touched []int

	sessions      map[int]ProviderSessionModel
	getSessionErr error
	setSessionErr error
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		conversations: map[int]ConversationModel{},
		messages:      map[int][]MessageModel{},
		sessions:      map[int]ProviderSessionModel{},
	}
}

func (r *fakeRepository) CreateConversation(title string) (ConversationModel, error) {
	if r.createErr != nil {
		return ConversationModel{}, r.createErr
	}
	r.nextConvID++
	model := ConversationModel{ID: r.nextConvID, Title: title, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	r.conversations[model.ID] = model
	return model, nil
}

func (r *fakeRepository) ConversationExists(id int) (bool, error) {
	if r.existsErr != nil {
		return false, r.existsErr
	}
	_, ok := r.conversations[id]
	return ok, nil
}

func (r *fakeRepository) ListConversations() ([]ConversationModel, error) {
	if r.listConvErr != nil {
		return nil, r.listConvErr
	}
	out := []ConversationModel{}
	for _, c := range r.conversations {
		out = append(out, c)
	}
	return out, nil
}

func (r *fakeRepository) TouchConversation(id int) error {
	if r.touchErr != nil {
		return r.touchErr
	}
	r.touched = append(r.touched, id)
	return nil
}

func (r *fakeRepository) DeleteConversation(id int) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	delete(r.conversations, id)
	delete(r.messages, id)
	return nil
}

func (r *fakeRepository) AddMessage(conversationID int, role, content, status string) (MessageModel, error) {
	if r.addErr != nil {
		return MessageModel{}, r.addErr
	}
	r.nextMsgID++
	model := MessageModel{ID: r.nextMsgID, ConversationID: conversationID, Role: role, Content: content, Status: status, CreatedAt: time.Now()}
	r.messages[conversationID] = append(r.messages[conversationID], model)
	return model, nil
}

func (r *fakeRepository) GetMessageInConversation(conversationID, messageID int) (MessageModel, bool, error) {
	for _, message := range r.messages[conversationID] {
		if message.ID == messageID {
			return message, true, nil
		}
	}
	return MessageModel{}, false, nil
}

func (r *fakeRepository) CompleteQuestion(conversationID, questionID int, answer string) (MessageModel, error) {
	answerModel, err := r.AddMessage(conversationID, RoleAssistant, answer, MessageStatusOK)
	if err != nil {
		return MessageModel{}, err
	}
	for index, message := range r.messages[conversationID] {
		if message.ID == questionID {
			r.messages[conversationID][index].Status = MessageStatusOK
		}
	}
	return answerModel, nil
}

func (r *fakeRepository) ListMessages(conversationID int) ([]MessageModel, error) {
	if r.listMsgErr != nil {
		return nil, r.listMsgErr
	}
	return r.messages[conversationID], nil
}

func (r *fakeRepository) GetProviderSession(conversationID int) (ProviderSessionModel, error) {
	if r.getSessionErr != nil {
		return ProviderSessionModel{}, r.getSessionErr
	}
	return r.sessions[conversationID], nil
}

func (r *fakeRepository) SetProviderSession(conversationID int, session ProviderSessionModel) error {
	if r.setSessionErr != nil {
		return r.setSessionErr
	}
	r.sessions[conversationID] = session
	return nil
}

func (r *fakeRepository) seedConversation(id int) {
	r.conversations[id] = ConversationModel{ID: id, Title: "seed"}
	if id > r.nextConvID {
		r.nextConvID = id
	}
}

// --- Chat tests ---

func TestChatNilAIService(t *testing.T) {
	service := NewService(nil, newFakeRepository(), nil)

	_, err := service.Chat(ChatRequestDto{Message: "oi"})

	if !errors.Is(err, ai.ErrServiceUnavailable) {
		t.Fatalf("expected ai.ErrServiceUnavailable, got %v", err)
	}
}

func TestChatBlankMessage(t *testing.T) {
	service := NewService(&fakeAIService{}, newFakeRepository(), nil)

	_, err := service.Chat(ChatRequestDto{Message: "   "})

	if !errors.Is(err, ErrInvalidConversation) {
		t.Fatalf("expected ErrInvalidConversation, got %v", err)
	}
}

func TestChatCreatesConversationAndPersists(t *testing.T) {
	repo := newFakeRepository()
	aiSvc := &fakeAIService{resp: ai.Response{Content: " Olá! ", Model: "llama3.1", Provider: "ollama"}}
	service := NewService(aiSvc, repo, nil)

	resp, err := service.Chat(ChatRequestDto{Message: "oi"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ConversationID == 0 {
		t.Fatal("expected a conversation to be created")
	}
	if resp.Message.Content != "Olá!" || resp.Message.Role != RoleAssistant {
		t.Fatalf("unexpected reply: %+v", resp.Message)
	}
	stored := repo.messages[resp.ConversationID]
	if len(stored) != 2 || stored[0].Role != RoleUser || stored[1].Role != RoleAssistant {
		t.Fatalf("expected user+assistant persisted, got %+v", stored)
	}
	if len(repo.touched) != 1 {
		t.Fatalf("expected conversation touched once, got %v", repo.touched)
	}
	if !strings.HasSuffix(aiSvc.gotReq.Prompt, "Assistente:") {
		t.Fatalf("prompt should invite the assistant, got %q", aiSvc.gotReq.Prompt)
	}
}

func TestChatUsesExistingConversationHistory(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(7)
	repo.messages[7] = []MessageModel{
		{Role: RoleUser, Content: "pergunta antiga"},
		{Role: RoleAssistant, Content: "resposta antiga"},
	}
	aiSvc := &fakeAIService{resp: ai.Response{Content: "nova resposta"}}
	service := NewService(aiSvc, repo, nil)

	resp, err := service.Chat(ChatRequestDto{ConversationID: 7, Message: "nova pergunta"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ConversationID != 7 {
		t.Fatalf("expected conversation 7, got %d", resp.ConversationID)
	}
	if !strings.Contains(aiSvc.gotReq.Prompt, "resposta antiga") {
		t.Fatalf("prompt should include prior history, got %q", aiSvc.gotReq.Prompt)
	}
}

func TestChatConversationNotFound(t *testing.T) {
	service := NewService(&fakeAIService{}, newFakeRepository(), nil)

	_, err := service.Chat(ChatRequestDto{ConversationID: 999, Message: "oi"})

	if !errors.Is(err, ErrConversationNotFound) {
		t.Fatalf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestChatAIError(t *testing.T) {
	service := NewService(&fakeAIService{err: errors.New("boom")}, newFakeRepository(), nil)

	_, err := service.Chat(ChatRequestDto{Message: "oi"})

	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected propagated AI error, got %v", err)
	}
}

func TestChatEmptyAIResponse(t *testing.T) {
	service := NewService(&fakeAIService{resp: ai.Response{Content: "   "}}, newFakeRepository(), nil)

	_, err := service.Chat(ChatRequestDto{Message: "oi"})

	if !errors.Is(err, ErrEmptyResponse) {
		t.Fatalf("expected ErrEmptyResponse, got %v", err)
	}
}

func TestChatCreateConversationError(t *testing.T) {
	repo := newFakeRepository()
	repo.createErr = errors.New("db down")
	service := NewService(&fakeAIService{}, repo, nil)

	_, err := service.Chat(ChatRequestDto{Message: "oi"})
	if err == nil || !strings.Contains(err.Error(), "db down") {
		t.Fatalf("expected create error, got %v", err)
	}
}

func TestChatAddMessageError(t *testing.T) {
	repo := newFakeRepository()
	repo.addErr = errors.New("insert failed")
	service := NewService(&fakeAIService{resp: ai.Response{Content: "ok"}}, repo, nil)

	_, err := service.Chat(ChatRequestDto{Message: "oi"})
	if err == nil || !strings.Contains(err.Error(), "insert failed") {
		t.Fatalf("expected add message error, got %v", err)
	}
}

// --- ChatStream tests ---

func TestChatStreamForwardsDeltasAndPersists(t *testing.T) {
	repo := newFakeRepository()
	fake := &streamingFakeAIService{deltas: []string{"Olá", ", mundo"}, resp: ai.Response{Content: "Olá, mundo", Model: "m", Provider: "p"}}
	service := NewService(fake, repo, nil)

	var collected []string
	resp, err := service.ChatStream(ChatRequestDto{Message: "oi"}, func(d string) error {
		collected = append(collected, d)
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Join(collected, "") != "Olá, mundo" {
		t.Fatalf("expected reassembled deltas, got %v", collected)
	}
	if resp.Message.Content != "Olá, mundo" {
		t.Fatalf("unexpected final response: %+v", resp)
	}
	if len(repo.messages[resp.ConversationID]) != 2 {
		t.Fatalf("expected both turns persisted")
	}
}

func TestChatStreamFallsBackToNonStreaming(t *testing.T) {
	service := NewService(&fakeAIService{resp: ai.Response{Content: "resposta inteira"}}, newFakeRepository(), nil)

	var collected []string
	_, err := service.ChatStream(ChatRequestDto{Message: "oi"}, func(d string) error {
		collected = append(collected, d)
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(collected) != 1 || collected[0] != "resposta inteira" {
		t.Fatalf("expected a single full-content delta, got %v", collected)
	}
}

func TestChatStreamConversationNotFound(t *testing.T) {
	service := NewService(&streamingFakeAIService{}, newFakeRepository(), nil)

	_, err := service.ChatStream(ChatRequestDto{ConversationID: 5, Message: "oi"}, func(string) error { return nil })
	if !errors.Is(err, ErrConversationNotFound) {
		t.Fatalf("expected ErrConversationNotFound, got %v", err)
	}
}

// --- Conversation/message queries ---

func TestListConversations(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(1)
	service := NewService(&fakeAIService{}, repo, nil)

	conversations, err := service.ListConversations()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(conversations) != 1 || conversations[0].ID != 1 {
		t.Fatalf("unexpected conversations: %+v", conversations)
	}
}

func TestListConversationsError(t *testing.T) {
	repo := newFakeRepository()
	repo.listConvErr = errors.New("boom")
	service := NewService(&fakeAIService{}, repo, nil)

	if _, err := service.ListConversations(); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetMessages(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(3)
	repo.messages[3] = []MessageModel{{ID: 1, Role: RoleUser, Content: "oi", CreatedAt: time.Now()}}
	service := NewService(&fakeAIService{}, repo, nil)

	messages, err := service.GetMessages(3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(messages) != 1 || messages[0].Content != "oi" || messages[0].CreatedAt == "" {
		t.Fatalf("unexpected messages: %+v", messages)
	}
}

func TestGetMessagesNotFound(t *testing.T) {
	service := NewService(&fakeAIService{}, newFakeRepository(), nil)

	if _, err := service.GetMessages(404); !errors.Is(err, ErrConversationNotFound) {
		t.Fatalf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestDeleteConversation(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(9)
	service := NewService(&fakeAIService{}, repo, nil)

	if err := service.DeleteConversation(9); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := repo.conversations[9]; ok {
		t.Fatal("expected conversation removed")
	}
}

func TestDeleteConversationNotFound(t *testing.T) {
	service := NewService(&fakeAIService{}, newFakeRepository(), nil)

	if err := service.DeleteConversation(123); !errors.Is(err, ErrConversationNotFound) {
		t.Fatalf("expected ErrConversationNotFound, got %v", err)
	}
}

func TestChatUsesAgentWhenToolsMatch(t *testing.T) {
	repo := newFakeRepository()
	agent := &fakeAgent{hasTools: true, resp: ai.Response{Content: "achei 3 arquivos", Model: "m", Provider: "p"}}
	service := NewService(&fakeAIService{}, repo, agent)

	resp, err := service.Chat(ChatRequestDto{Message: "procura o pdf do ipva"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Message.Content != "achei 3 arquivos" {
		t.Fatalf("expected the agent reply, got %q", resp.Message.Content)
	}
	if agent.gotMessage != "procura o pdf do ipva" {
		t.Fatalf("agent should receive the user message, got %q", agent.gotMessage)
	}
	if len(repo.messages[resp.ConversationID]) != 2 {
		t.Fatalf("expected both turns persisted")
	}
}

func TestChatStreamUsesAgentDeltas(t *testing.T) {
	repo := newFakeRepository()
	agent := &fakeAgent{hasTools: true, deltas: []string{"achei ", "tudo"}, resp: ai.Response{Content: "achei tudo"}}
	service := NewService(&fakeAIService{}, repo, agent)

	var collected []string
	resp, err := service.ChatStream(ChatRequestDto{Message: "busca foto"}, func(d string) error {
		collected = append(collected, d)
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Join(collected, "") != "achei tudo" || resp.Message.Content != "achei tudo" {
		t.Fatalf("unexpected agent stream: %v / %+v", collected, resp)
	}
}

func TestChatSkipsAgentWhenNoToolMatch(t *testing.T) {
	repo := newFakeRepository()
	agent := &fakeAgent{hasTools: false}
	service := NewService(&fakeAIService{resp: ai.Response{Content: "olá!"}}, repo, agent)

	resp, err := service.Chat(ChatRequestDto{Message: "bom dia"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Message.Content != "olá!" {
		t.Fatalf("expected the plain AI reply, got %q", resp.Message.Content)
	}
}

func TestMakeTitleTruncates(t *testing.T) {
	long := strings.Repeat("a", 100)
	title := makeTitle(long + "\nsegunda linha")
	if len([]rune(title)) > maxTitleLength+1 {
		t.Fatalf("title not truncated: %q", title)
	}
	if strings.Contains(title, "segunda linha") {
		t.Fatalf("title should use only the first line, got %q", title)
	}
}

func TestCapHistory(t *testing.T) {
	messages := make([]ChatMessageDto, maxHistoryMessages+5)
	for i := range messages {
		messages[i] = ChatMessageDto{Role: RoleUser, Content: "m"}
	}
	if got := capHistory(messages); len(got) != maxHistoryMessages {
		t.Fatalf("expected cap to %d, got %d", maxHistoryMessages, len(got))
	}
}

// --- failed question and retry ---

func statusesOf(messages []MessageModel) []string {
	statuses := make([]string, 0, len(messages))
	for _, message := range messages {
		statuses = append(statuses, message.Role+":"+message.Status)
	}
	return statuses
}

func TestChatGenerationFailureLeavesQuestionFailedAndStoresNoAnswer(t *testing.T) {
	cases := map[string]*fakeAIService{
		"error":          {err: errors.New("boom")},
		"empty response": {resp: ai.Response{Content: "  "}},
	}
	for name, aiSvc := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newFakeRepository()
			repo.seedConversation(1)
			service := NewService(aiSvc, repo, nil)

			if _, err := service.Chat(ChatRequestDto{ConversationID: 1, Message: "oi"}); err == nil {
				t.Fatal("expected error")
			}

			stored := repo.messages[1]
			if len(stored) != 1 || stored[0].Role != RoleUser || stored[0].Status != MessageStatusFailed {
				t.Fatalf("expected one failed question, got %v", statusesOf(stored))
			}
		})
	}
}

func TestChatSuccessMarksQuestionOK(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(&fakeAIService{resp: ai.Response{Content: "oi!"}}, repo, nil)

	resp, err := service.Chat(ChatRequestDto{Message: "oi"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := statusesOf(repo.messages[resp.ConversationID])
	if len(got) != 2 || got[0] != "user:ok" || got[1] != "assistant:ok" {
		t.Fatalf("unexpected statuses %v", got)
	}
}

func TestChatHistoryIgnoresFailedQuestions(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(7)
	repo.messages[7] = []MessageModel{
		{ID: 1, Role: RoleUser, Content: "pergunta que falhou", Status: MessageStatusFailed},
	}
	aiSvc := &fakeAIService{resp: ai.Response{Content: "resposta"}}
	service := NewService(aiSvc, repo, nil)

	if _, err := service.Chat(ChatRequestDto{ConversationID: 7, Message: "nova pergunta"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.Contains(aiSvc.gotReq.Prompt, "pergunta que falhou") {
		t.Fatalf("prompt must ignore failed questions, got %q", aiSvc.gotReq.Prompt)
	}
	if !strings.Contains(aiSvc.gotReq.Prompt, "nova pergunta") {
		t.Fatalf("prompt must carry the new question, got %q", aiSvc.gotReq.Prompt)
	}
}

func TestChatRetryAnswersExistingQuestionWithoutDuplicating(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(7)
	repo.messages[7] = []MessageModel{
		{ID: 1, Role: RoleUser, Content: "antiga", Status: MessageStatusOK},
		{ID: 2, Role: RoleAssistant, Content: "resposta antiga", Status: MessageStatusOK},
		{ID: 3, Role: RoleUser, Content: "pergunta que falhou", Status: MessageStatusFailed},
	}
	repo.nextMsgID = 3
	aiSvc := &fakeAIService{resp: ai.Response{Content: "agora deu"}}
	service := NewService(aiSvc, repo, nil)

	resp, err := service.Chat(ChatRequestDto{ConversationID: 7, RetryMessageID: 3, Message: "ignorada"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := statusesOf(repo.messages[7])
	want := []string{"user:ok", "assistant:ok", "user:ok", "assistant:ok"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("expected %v, got %v", want, got)
	}
	if resp.Message.Content != "agora deu" {
		t.Fatalf("unexpected reply %+v", resp.Message)
	}
	if !strings.Contains(aiSvc.gotReq.Prompt, "pergunta que falhou") || strings.Contains(aiSvc.gotReq.Prompt, "ignorada") {
		t.Fatalf("retry must answer the stored question, got %q", aiSvc.gotReq.Prompt)
	}
}

func TestChatRetryGenerationFailureKeepsQuestionFailed(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(7)
	repo.messages[7] = []MessageModel{{ID: 1, Role: RoleUser, Content: "q", Status: MessageStatusFailed}}
	service := NewService(&fakeAIService{err: errors.New("boom")}, repo, nil)

	if _, err := service.Chat(ChatRequestDto{ConversationID: 7, RetryMessageID: 1}); err == nil {
		t.Fatal("expected error")
	}

	got := statusesOf(repo.messages[7])
	if len(got) != 1 || got[0] != "user:failed" {
		t.Fatalf("unexpected statuses %v", got)
	}
}

func TestChatRetryInvalid(t *testing.T) {
	cases := map[string]struct {
		input    ChatRequestDto
		messages map[int][]MessageModel
		wantErr  error
	}{
		"no conversation id": {
			input:   ChatRequestDto{RetryMessageID: 1},
			wantErr: ErrInvalidRetry,
		},
		"conversation does not exist": {
			input:   ChatRequestDto{ConversationID: 99, RetryMessageID: 1},
			wantErr: ErrConversationNotFound,
		},
		"message in another conversation": {
			input: ChatRequestDto{ConversationID: 7, RetryMessageID: 5},
			messages: map[int][]MessageModel{
				8: {{ID: 5, Role: RoleUser, Content: "q", Status: MessageStatusFailed}},
			},
			wantErr: ErrInvalidRetry,
		},
		"message already ok": {
			input: ChatRequestDto{ConversationID: 7, RetryMessageID: 1},
			messages: map[int][]MessageModel{
				7: {{ID: 1, Role: RoleUser, Content: "q", Status: MessageStatusOK}},
			},
			wantErr: ErrInvalidRetry,
		},
		"message from assistant": {
			input: ChatRequestDto{ConversationID: 7, RetryMessageID: 1},
			messages: map[int][]MessageModel{
				7: {{ID: 1, Role: RoleAssistant, Content: "a", Status: MessageStatusFailed}},
			},
			wantErr: ErrInvalidRetry,
		},
		"message is not the last": {
			input: ChatRequestDto{ConversationID: 7, RetryMessageID: 1},
			messages: map[int][]MessageModel{
				7: {
					{ID: 1, Role: RoleUser, Content: "q", Status: MessageStatusFailed},
					{ID: 2, Role: RoleUser, Content: "q2", Status: MessageStatusOK},
				},
			},
			wantErr: ErrInvalidRetry,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			repo := newFakeRepository()
			repo.seedConversation(7)
			repo.seedConversation(8)
			for conversationID, messages := range tc.messages {
				repo.messages[conversationID] = messages
			}
			service := NewService(&fakeAIService{resp: ai.Response{Content: "x"}}, repo, nil)

			_, err := service.Chat(tc.input)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestGetMessagesExposesStatus(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(3)
	repo.messages[3] = []MessageModel{{ID: 1, Role: RoleUser, Content: "oi", Status: MessageStatusFailed, CreatedAt: time.Now()}}
	service := NewService(&fakeAIService{}, repo, nil)

	messages, err := service.GetMessages(3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(messages) != 1 || messages[0].Status != MessageStatusFailed {
		t.Fatalf("unexpected messages %+v", messages)
	}
}

func TestMessageAndConversationDtosLabelStoredWallClockWithServerOffset(t *testing.T) {
	originalLocation := time.Local
	time.Local = time.FixedZone("server", -3*60*60)
	defer func() { time.Local = originalLocation }()

	storedTime := time.Date(2026, 12, 3, 22, 55, 10, 0, time.UTC)

	messageDto := toMessageDto(MessageModel{CreatedAt: storedTime})
	conversationDto := toConversationDto(ConversationModel{CreatedAt: storedTime, UpdatedAt: storedTime})

	for label, formatted := range map[string]string{
		"message created_at":      messageDto.CreatedAt,
		"conversation created_at": conversationDto.CreatedAt,
		"conversation updated_at": conversationDto.UpdatedAt,
	} {
		if formatted != "2026-12-03T22:55:10-03:00" {
			t.Fatalf("%s = %s", label, formatted)
		}
	}
}

func assertFailedQuestion(t *testing.T, err error, wantConversationID, wantMessageID int) {
	t.Helper()
	var failedQuestion *FailedQuestionError
	if !errors.As(err, &failedQuestion) {
		t.Fatalf("expected FailedQuestionError, got %v", err)
	}
	if failedQuestion.ConversationID != wantConversationID || failedQuestion.MessageID != wantMessageID {
		t.Fatalf("expected ids %d/%d, got %d/%d", wantConversationID, wantMessageID, failedQuestion.ConversationID, failedQuestion.MessageID)
	}
}

func TestChatGenerationFailureOnNewQuestionReturnsFailedQuestionIDs(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(&fakeAIService{err: ai.ErrServiceUnavailable}, repo, nil)

	_, err := service.Chat(ChatRequestDto{Message: "oi"})

	if !errors.Is(err, ai.ErrServiceUnavailable) {
		t.Fatalf("expected ai.ErrServiceUnavailable through Unwrap, got %v", err)
	}
	var conversationID int
	for id := range repo.messages {
		conversationID = id
	}
	stored := repo.messages[conversationID]
	if len(stored) != 1 {
		t.Fatalf("expected one stored question, got %v", statusesOf(stored))
	}
	assertFailedQuestion(t, err, conversationID, stored[0].ID)
}

func TestChatStreamGenerationFailureReturnsFailedQuestionIDs(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(4)
	service := NewService(&fakeAIService{err: ai.ErrProviderTimeout}, repo, nil)

	_, err := service.ChatStream(ChatRequestDto{ConversationID: 4, Message: "oi"}, func(string) error { return nil })

	if !errors.Is(err, ai.ErrProviderTimeout) {
		t.Fatalf("expected ai.ErrProviderTimeout through Unwrap, got %v", err)
	}
	assertFailedQuestion(t, err, 4, repo.messages[4][0].ID)
}

func TestChatRetryGenerationFailureReturnsRetriedMessageID(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(7)
	repo.messages[7] = []MessageModel{{ID: 1, Role: RoleUser, Content: "q", Status: MessageStatusFailed}}
	service := NewService(&fakeAIService{err: ai.ErrModelNotInstalled}, repo, nil)

	_, err := service.Chat(ChatRequestDto{ConversationID: 7, RetryMessageID: 1})

	if !errors.Is(err, ai.ErrModelNotInstalled) {
		t.Fatalf("expected ai.ErrModelNotInstalled through Unwrap, got %v", err)
	}
	assertFailedQuestion(t, err, 7, 1)
}

func TestChatEmptyResponseReturnsFailedQuestionIDs(t *testing.T) {
	repo := newFakeRepository()
	repo.seedConversation(2)
	service := NewService(&fakeAIService{resp: ai.Response{Content: " "}}, repo, nil)

	_, err := service.Chat(ChatRequestDto{ConversationID: 2, Message: "oi"})

	if !errors.Is(err, ErrEmptyResponse) {
		t.Fatalf("expected ErrEmptyResponse, got %v", err)
	}
	assertFailedQuestion(t, err, 2, repo.messages[2][0].ID)
}

func TestChatFailuresBeforeQuestionIsStoredAreNotFailedQuestionErrors(t *testing.T) {
	repo := newFakeRepository()
	service := NewService(&fakeAIService{}, repo, nil)

	_, blankErr := service.Chat(ChatRequestDto{Message: " "})
	_, missingErr := service.Chat(ChatRequestDto{ConversationID: 99, Message: "oi"})
	_, retryErr := service.Chat(ChatRequestDto{RetryMessageID: 1})

	for name, err := range map[string]error{"blank": blankErr, "missing": missingErr, "retry": retryErr} {
		var failedQuestion *FailedQuestionError
		if err == nil || errors.As(err, &failedQuestion) {
			t.Fatalf("%s: expected plain error, got %v", name, err)
		}
	}
}
