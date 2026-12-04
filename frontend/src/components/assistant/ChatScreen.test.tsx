import { fireEvent, render as rtlRender, screen } from '@testing-library/react';
import type { ReactElement } from 'react';
import { MemoryRouter } from 'react-router-dom';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string) => key,
    }),
}));

const mockUseAssistantChat = jest.fn();
jest.mock('./useAssistantChat', () => ({
    __esModule: true,
    default: () => mockUseAssistantChat(),
}));

jest.mock('./ConversationSidebar', () => ({
    __esModule: true,
    default: () => <div data-testid="conversation-sidebar" />,
}));

import ChatScreen from './ChatScreen';

const render = (ui: ReactElement) => rtlRender(<MemoryRouter>{ui}</MemoryRouter>);

const baseState = {
    conversations: [],
    isLoadingConversations: false,
    conversationsError: null,
    reloadConversations: jest.fn(),
    conversationId: null,
    messages: [],
    input: '',
    isLoading: false,
    chatFailure: null,
    isAIUnavailable: false,
    setInput: jest.fn(),
    send: jest.fn(),
    retryQuestion: jest.fn(),
    selectConversation: jest.fn(),
    newConversation: jest.fn(),
    removeConversation: jest.fn(),
};

describe('components/assistant/ChatScreen', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    it('shows the empty state when there are no messages', () => {
        mockUseAssistantChat.mockReturnValue({ ...baseState });

        render(<ChatScreen />);

        expect(screen.getByText('ASSISTANT_EMPTY')).toBeInTheDocument();
    });

    it('uses the shared page header as the single h1 and keeps the composer inside the sized chat area', () => {
        mockUseAssistantChat.mockReturnValue({ ...baseState });

        render(<ChatScreen />);

        const headings = screen.getAllByRole('heading', { level: 1 });
        expect(headings).toHaveLength(1);
        expect(headings[0]).toHaveTextContent('ASSISTANT_TITLE');
        expect(screen.getByText('ASSISTANT_SUBTITLE')).toBeInTheDocument();
        const chatArea = screen.getByTestId('assistant-messages').parentElement?.parentElement;
        expect(chatArea).toContainElement(screen.getByRole('textbox', { name: 'ASSISTANT_PLACEHOLDER' }));
        expect(chatArea).toContainElement(screen.getByTestId('conversation-sidebar'));
    });

    it('renders user and assistant bubbles', () => {
        mockUseAssistantChat.mockReturnValue({
            ...baseState,
            messages: [
                { role: 'user', content: 'oi' },
                { role: 'assistant', content: 'olá!' },
            ],
        });

        render(<ChatScreen />);

        expect(screen.getByText('oi')).toBeInTheDocument();
        expect(screen.getByText('olá!')).toBeInTheDocument();
        expect(screen.queryByText('ASSISTANT_EMPTY')).not.toBeInTheDocument();
    });

    it('shows the thinking indicator inside a pending assistant bubble', () => {
        mockUseAssistantChat.mockReturnValue({
            ...baseState,
            isLoading: true,
            messages: [
                { role: 'user', content: 'oi' },
                { role: 'assistant', content: '' },
            ],
        });

        render(<ChatScreen />);

        expect(screen.getByText('ASSISTANT_THINKING')).toBeInTheDocument();
    });

    it('shows the generic error when the failure has no server message', () => {
        mockUseAssistantChat.mockReturnValue({ ...baseState, chatFailure: {} });

        render(<ChatScreen />);

        expect(screen.getByRole('alert')).toHaveTextContent('ASSISTANT_ERROR');
        expect(screen.queryByText('ASSISTANT_OPEN_AI_SETTINGS')).not.toBeInTheDocument();
    });

    it('shows the server message verbatim when the failure has one', () => {
        mockUseAssistantChat.mockReturnValue({
            ...baseState,
            chatFailure: { message: 'Mensagem do servidor', status: 500 },
        });

        render(<ChatScreen />);

        expect(screen.getByRole('alert')).toHaveTextContent('Mensagem do servidor');
        expect(screen.queryByText('ASSISTANT_OPEN_AI_SETTINGS')).not.toBeInTheDocument();
    });

    it('links to the AI settings section when the AI is unavailable', () => {
        mockUseAssistantChat.mockReturnValue({
            ...baseState,
            chatFailure: { message: 'IA indisponível', status: 503 },
            isAIUnavailable: true,
        });

        render(<ChatScreen />);

        expect(screen.getByRole('alert')).toHaveTextContent('IA indisponível');
        expect(screen.getByRole('link', { name: 'ASSISTANT_OPEN_AI_SETTINGS' })).toHaveAttribute(
            'href',
            '/settings#ai-providers'
        );
    });

    it('marks a failed question and retries it on click', () => {
        const retryQuestion = jest.fn();
        mockUseAssistantChat.mockReturnValue({
            ...baseState,
            retryQuestion,
            messages: [{ id: 21, role: 'user', content: 'oi', status: 'failed' }],
        });

        render(<ChatScreen />);
        expect(screen.getByText('ASSISTANT_MESSAGE_FAILED')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'ASSISTANT_RETRY' }));

        expect(retryQuestion).toHaveBeenCalledWith(21);
    });

    it('disables the retry button while loading and hides the mark for answered questions', () => {
        mockUseAssistantChat.mockReturnValue({
            ...baseState,
            isLoading: true,
            messages: [
                { id: 21, role: 'user', content: 'oi', status: 'failed' },
                { id: 22, role: 'user', content: 'ok', status: 'ok' },
            ],
        });

        render(<ChatScreen />);

        expect(screen.getByRole('button', { name: 'ASSISTANT_RETRY' })).toBeDisabled();
        expect(screen.getAllByText('ASSISTANT_MESSAGE_FAILED')).toHaveLength(1);
    });

    it('updates the input on change', () => {
        const setInput = jest.fn();
        mockUseAssistantChat.mockReturnValue({ ...baseState, setInput });

        render(<ChatScreen />);
        fireEvent.change(screen.getByLabelText('ASSISTANT_PLACEHOLDER'), {
            target: { value: 'oi' },
        });

        expect(setInput).toHaveBeenCalledWith('oi');
    });

    it('sends on send-button click', () => {
        const send = jest.fn();
        mockUseAssistantChat.mockReturnValue({ ...baseState, input: 'oi', send });

        render(<ChatScreen />);
        fireEvent.click(screen.getByLabelText('ASSISTANT_SEND'));

        expect(send).toHaveBeenCalled();
    });

    it('disables the send button when the input is blank', () => {
        mockUseAssistantChat.mockReturnValue({ ...baseState, input: '   ' });

        render(<ChatScreen />);

        expect(screen.getByLabelText('ASSISTANT_SEND')).toBeDisabled();
    });

    it('sends on Enter and not on Shift+Enter', () => {
        const send = jest.fn();
        mockUseAssistantChat.mockReturnValue({ ...baseState, input: 'oi', send });

        render(<ChatScreen />);
        const field = screen.getByLabelText('ASSISTANT_PLACEHOLDER');

        fireEvent.keyDown(field, { key: 'Enter', shiftKey: true });
        expect(send).not.toHaveBeenCalled();

        fireEvent.keyDown(field, { key: 'Enter' });
        expect(send).toHaveBeenCalledTimes(1);
    });
});
