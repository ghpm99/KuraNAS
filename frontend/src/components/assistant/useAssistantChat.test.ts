import { act, renderHook, waitFor } from '@testing-library/react';

const mockEnqueueSnackbar = jest.fn();

jest.mock('notistack', () => ({
    useSnackbar: () => ({ enqueueSnackbar: mockEnqueueSnackbar }),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({ t: (key: string) => key }),
}));

jest.mock('@/service/assistant', () => ({
    streamChatMessage: jest.fn(),
    listConversations: jest.fn(),
    getConversationMessages: jest.fn(),
    deleteConversation: jest.fn(),
}));

import {
    deleteConversation,
    getConversationMessages,
    listConversations,
    streamChatMessage,
    type ChatStreamCallbacks,
} from '@/service/assistant';
import { useAssistantChat } from './useAssistantChat';

const mockedStream = streamChatMessage as jest.Mock;
const mockedList = listConversations as jest.Mock;
const mockedGetMessages = getConversationMessages as jest.Mock;
const mockedDelete = deleteConversation as jest.Mock;

const conversation = (id: number) => ({ id, title: `Conversa ${id}`, created_at: '', updated_at: '' });

describe('components/assistant/useAssistantChat', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedList.mockResolvedValue([]);
        mockedGetMessages.mockResolvedValue([]);
        mockedDelete.mockResolvedValue(undefined);
    });

    it('loads conversations on mount', async () => {
        mockedList.mockResolvedValue([conversation(1)]);
        const { result } = renderHook(() => useAssistantChat());

        await waitFor(() => expect(result.current.conversations).toHaveLength(1));
        expect(result.current.messages).toEqual([]);
        expect(result.current.conversationId).toBeNull();
    });

    it('exposes the server message and an empty list when the initial load fails', async () => {
        mockedList.mockRejectedValue({ response: { data: { error: 'Falha do servidor' } } });
        const { result } = renderHook(() => useAssistantChat());

        await waitFor(() => expect(result.current.isLoadingConversations).toBe(false));
        expect(result.current.conversations).toEqual([]);
        expect(result.current.conversationsError).toEqual({ message: 'Falha do servidor' });
    });

    it('exposes an error marker without message when the server sends none', async () => {
        mockedList.mockRejectedValue(new Error('down'));
        const { result } = renderHook(() => useAssistantChat());

        await waitFor(() => expect(result.current.conversationsError).toEqual({ message: undefined }));
    });

    it('is loading during the initial load', async () => {
        const { result } = renderHook(() => useAssistantChat());

        expect(result.current.isLoadingConversations).toBe(true);
        await waitFor(() => expect(result.current.isLoadingConversations).toBe(false));
        expect(result.current.conversationsError).toBeNull();
    });

    it('reloadConversations clears the error, shows loading and reloads', async () => {
        mockedList.mockRejectedValueOnce(new Error('down'));
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(result.current.conversationsError).not.toBeNull());

        let resolveList: (value: ReturnType<typeof conversation>[]) => void = () => undefined;
        mockedList.mockReturnValueOnce(new Promise((resolve) => (resolveList = resolve)));
        let reloading: Promise<void> = Promise.resolve();
        act(() => {
            reloading = result.current.reloadConversations();
        });

        expect(result.current.isLoadingConversations).toBe(true);
        expect(result.current.conversationsError).toBeNull();

        await act(async () => {
            resolveList([conversation(1)]);
            await reloading;
        });

        expect(result.current.isLoadingConversations).toBe(false);
        expect(result.current.conversations).toHaveLength(1);
    });

    it('keeps the listed conversations when a background refresh fails', async () => {
        mockedList.mockResolvedValueOnce([conversation(1)]);
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(result.current.conversations).toHaveLength(1));

        mockedList.mockRejectedValueOnce(new Error('down'));
        await act(async () => {
            await result.current.removeConversation(1);
        });

        expect(result.current.conversations).toHaveLength(1);
    });

    it('streams deltas, finalizes and adopts the conversation id', async () => {
        mockedStream.mockImplementation(async (_request, callbacks: ChatStreamCallbacks) => {
            callbacks.onDelta('Olá');
            callbacks.onDone({
                conversation_id: 42,
                message: { role: 'assistant', content: 'Olá!' },
                model: 'm',
                provider: 'p',
            });
        });
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        act(() => result.current.setInput('oi'));
        await act(async () => {
            await result.current.send();
        });

        expect(mockedStream).toHaveBeenCalledWith({ conversationId: null, message: 'oi' }, expect.any(Object));
        expect(result.current.messages).toEqual([
            { localKey: expect.any(String), role: 'user', content: 'oi' },
            { localKey: expect.any(String), role: 'assistant', content: 'Olá!' },
        ]);
        expect(result.current.conversationId).toBe(42);
        // refreshed after creating a new conversation
        expect(mockedList).toHaveBeenCalledTimes(2);
    });

    it('ignores empty input', async () => {
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        act(() => result.current.setInput('   '));
        await act(async () => {
            await result.current.send();
        });

        expect(mockedStream).not.toHaveBeenCalled();
    });

    it('drops the placeholder and flags error when the stream fails', async () => {
        mockedStream.mockImplementation(async (_request, callbacks: ChatStreamCallbacks) => {
            callbacks.onError({});
        });
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        act(() => result.current.setInput('oi'));
        await act(async () => {
            await result.current.send();
        });

        expect(result.current.chatFailure).toEqual({});
        expect(result.current.messages).toEqual([]);
        expect(result.current.input).toBe('oi');
    });

    it('keeps the server failure and flags the AI as unavailable only for 503', async () => {
        mockedStream.mockImplementationOnce(async (_request, callbacks: ChatStreamCallbacks) => {
            callbacks.onError({ message: 'sem IA', status: 503 });
        });
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        act(() => result.current.setInput('oi'));
        await act(async () => {
            await result.current.send();
        });

        expect(result.current.chatFailure).toEqual({ message: 'sem IA', status: 503 });
        expect(result.current.isAIUnavailable).toBe(true);

        mockedStream.mockImplementationOnce(async (_request, callbacks: ChatStreamCallbacks) => {
            callbacks.onError({ message: 'quebrou', status: 500 });
        });
        act(() => result.current.setInput('de novo'));
        await act(async () => {
            await result.current.send();
        });

        expect(result.current.chatFailure).toEqual({ message: 'quebrou', status: 500 });
        expect(result.current.isAIUnavailable).toBe(false);
    });

    it('clears the failure when sending again', async () => {
        mockedStream.mockImplementationOnce(async (_request, callbacks: ChatStreamCallbacks) => {
            callbacks.onError({ message: 'sem IA', status: 503 });
        });
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());
        act(() => result.current.setInput('oi'));
        await act(async () => {
            await result.current.send();
        });

        mockedStream.mockImplementationOnce(async () => {});
        act(() => result.current.setInput('outra'));
        await act(async () => {
            await result.current.send();
        });

        expect(result.current.chatFailure).toBeNull();
    });

    it('keeps partial content when an error arrives mid-stream', async () => {
        mockedStream.mockImplementation(async (_request, callbacks: ChatStreamCallbacks) => {
            callbacks.onDelta('parcial');
            callbacks.onError({ conversationId: 3, messageId: 4 });
        });
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        act(() => result.current.setInput('oi'));
        await act(async () => {
            await result.current.send();
        });

        expect(result.current.messages).toEqual([
            { localKey: expect.any(String), id: 4, role: 'user', content: 'oi', status: 'failed' },
            { localKey: expect.any(String), role: 'assistant', content: 'parcial' },
        ]);
    });

    it('selects a conversation and loads its messages', async () => {
        mockedGetMessages.mockResolvedValue([
            { id: 1, role: 'user', content: 'oi', status: 'ok', created_at: '' },
            { id: 2, role: 'assistant', content: 'olá', status: 'ok', created_at: '' },
        ]);
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        await act(async () => {
            await result.current.selectConversation(5);
        });

        expect(result.current.conversationId).toBe(5);
        expect(result.current.messages).toEqual([
            { localKey: expect.any(String), id: 1, role: 'user', content: 'oi', status: 'ok' },
            { localKey: expect.any(String), id: 2, role: 'assistant', content: 'olá', status: 'ok' },
        ]);
    });

    it('keeps the failed status of a stored question', async () => {
        mockedGetMessages.mockResolvedValue([
            { id: 7, role: 'user', content: 'oi', status: 'failed', created_at: '' },
        ]);
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        await act(async () => {
            await result.current.selectConversation(5);
        });

        expect(result.current.messages).toEqual([
            { localKey: expect.any(String), id: 7, role: 'user', content: 'oi', status: 'failed' },
        ]);
    });

    it('marks the question as failed and adopts the new conversation when the reply fails after saving', async () => {
        mockedStream.mockImplementation(async (_request, callbacks: ChatStreamCallbacks) => {
            callbacks.onError({ message: 'sem IA', status: 503, conversationId: 9, messageId: 21 });
        });
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        act(() => result.current.setInput('oi'));
        await act(async () => {
            await result.current.send();
        });

        expect(result.current.messages).toEqual([
            { localKey: expect.any(String), id: 21, role: 'user', content: 'oi', status: 'failed' },
        ]);
        expect(result.current.conversationId).toBe(9);
        expect(mockedList).toHaveBeenCalledTimes(2);
        expect(result.current.input).toBe('');
    });

    it('returns the text to the input and drops the question when it was not saved', async () => {
        mockedStream.mockImplementation(async (_request, callbacks: ChatStreamCallbacks) => {
            callbacks.onError({ message: 'inválido', status: 400 });
        });
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        act(() => result.current.setInput('oi'));
        await act(async () => {
            await result.current.send();
        });

        expect(result.current.messages).toEqual([]);
        expect(result.current.input).toBe('oi');
        expect(result.current.conversationId).toBeNull();
    });

    describe('retryQuestion', () => {
        const openConversationWithFailedQuestion = async () => {
            mockedGetMessages.mockResolvedValue([
                { id: 7, role: 'user', content: 'oi', status: 'failed', created_at: '' },
            ]);
            const rendered = renderHook(() => useAssistantChat());
            await waitFor(() => expect(mockedList).toHaveBeenCalled());
            await act(async () => {
                await rendered.result.current.selectConversation(5);
            });
            return rendered.result;
        };

        it('does nothing without a current conversation', async () => {
            const { result } = renderHook(() => useAssistantChat());
            await waitFor(() => expect(mockedList).toHaveBeenCalled());

            await act(async () => {
                await result.current.retryQuestion(7);
            });

            expect(mockedStream).not.toHaveBeenCalled();
        });

        it('sends retry_message_id with the conversation and clears the mark on success', async () => {
            mockedStream.mockImplementation(async (_request, callbacks: ChatStreamCallbacks) => {
                callbacks.onDelta('Olá');
                callbacks.onDone({
                    conversation_id: 5,
                    message: { role: 'assistant', content: 'Olá!' },
                    model: 'm',
                    provider: 'p',
                });
            });
            const result = await openConversationWithFailedQuestion();

            await act(async () => {
                await result.current.retryQuestion(7);
            });

            expect(mockedStream).toHaveBeenCalledWith(
                { conversationId: 5, message: '', retryMessageId: 7 },
                expect.any(Object)
            );
            expect(result.current.messages).toEqual([
                { localKey: expect.any(String), id: 7, role: 'user', content: 'oi' },
                { localKey: expect.any(String), role: 'assistant', content: 'Olá!' },
            ]);
            expect(result.current.isLoading).toBe(false);
        });

        it('marks the question as failed again when the retry fails', async () => {
            mockedStream.mockImplementation(async (_request, callbacks: ChatStreamCallbacks) => {
                callbacks.onError({ message: 'sem IA', status: 503, conversationId: 5, messageId: 7 });
            });
            const result = await openConversationWithFailedQuestion();

            await act(async () => {
                await result.current.retryQuestion(7);
            });

            expect(result.current.messages).toEqual([
                { localKey: expect.any(String), id: 7, role: 'user', content: 'oi', status: 'failed' },
            ]);
            expect(result.current.chatFailure).toEqual({
                message: 'sem IA',
                status: 503,
                conversationId: 5,
                messageId: 7,
            });
        });

        it('does not retry while a request is in flight', async () => {
            let release: () => void = () => {};
            mockedStream.mockImplementation(
                () =>
                    new Promise<void>((resolve) => {
                        release = resolve;
                    })
            );
            const result = await openConversationWithFailedQuestion();

            let firstRetry: Promise<void> = Promise.resolve();
            act(() => {
                firstRetry = result.current.retryQuestion(7);
            });
            await waitFor(() => expect(result.current.isLoading).toBe(true));
            await act(async () => {
                await result.current.retryQuestion(7);
            });

            expect(mockedStream).toHaveBeenCalledTimes(1);
            await act(async () => {
                release();
                await firstRetry;
            });
        });
    });

    it('flags error when loading a conversation fails', async () => {
        mockedGetMessages.mockRejectedValue(new Error('boom'));
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        await act(async () => {
            await result.current.selectConversation(5);
        });

        expect(result.current.chatFailure).toEqual({});
    });

    it('starts a new conversation', async () => {
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        await act(async () => {
            await result.current.selectConversation(5);
        });
        act(() => result.current.newConversation());

        expect(result.current.conversationId).toBeNull();
        expect(result.current.messages).toEqual([]);
    });

    it('removes the active conversation and clears it', async () => {
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());
        await act(async () => {
            await result.current.selectConversation(5);
        });

        await act(async () => {
            await result.current.removeConversation(5);
        });

        expect(mockedDelete).toHaveBeenCalledWith(5);
        expect(result.current.conversationId).toBeNull();
        expect(result.current.messages).toEqual([]);
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ASSISTANT_DELETE_SUCCESS', {
            variant: 'success',
        });
    });

    it('reloads the conversation list after a successful deletion', async () => {
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalledTimes(1));

        await act(async () => {
            await result.current.removeConversation(5);
        });

        expect(mockedList).toHaveBeenCalledTimes(2);
    });

    it('shows the server message on a failed deletion without touching the chat failure', async () => {
        mockedDelete.mockRejectedValue({
            response: { data: { error: 'Conversa não encontrada.' } },
        });
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        await act(async () => {
            await result.current.removeConversation(9);
        });

        expect(result.current.chatFailure).toBeNull();
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('Conversa não encontrada.', {
            variant: 'error',
        });
    });

    it('falls back to the generic deletion error when the server sends no message', async () => {
        mockedDelete.mockRejectedValue(new Error('boom'));
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        await act(async () => {
            await result.current.removeConversation(9);
        });

        expect(result.current.chatFailure).toBeNull();
        expect(mockEnqueueSnackbar).toHaveBeenCalledWith('ASSISTANT_DELETE_ERROR', {
            variant: 'error',
        });
    });

    it('does not send while a previous request is in flight', async () => {
        let release: () => void = () => {};
        mockedStream.mockImplementation(
            () =>
                new Promise<void>((resolve) => {
                    release = resolve;
                })
        );
        const { result } = renderHook(() => useAssistantChat());
        await waitFor(() => expect(mockedList).toHaveBeenCalled());

        act(() => result.current.setInput('primeira'));
        let firstSend: Promise<void> = Promise.resolve();
        act(() => {
            firstSend = result.current.send();
        });
        await waitFor(() => expect(result.current.isLoading).toBe(true));

        act(() => result.current.setInput('segunda'));
        await act(async () => {
            await result.current.send();
        });

        expect(mockedStream).toHaveBeenCalledTimes(1);
        await act(async () => {
            release();
            await firstSend;
        });
    });

    describe('switching view during a stream', () => {
        const storedConversationB = [
            { id: 11, role: 'user', content: 'pergunta B', status: 'ok', created_at: '' },
            { id: 12, role: 'assistant', content: 'resposta B', status: 'ok', created_at: '' },
        ];

        const startStreamInConversationA = async () => {
            let streamCallbacks: ChatStreamCallbacks | undefined;
            mockedStream.mockImplementation(async (_request, callbacks: ChatStreamCallbacks) => {
                streamCallbacks = callbacks;
            });
            const hook = renderHook(() => useAssistantChat());
            await waitFor(() => expect(mockedList).toHaveBeenCalled());
            act(() => hook.result.current.setInput('pergunta A'));
            await act(async () => {
                await hook.result.current.send();
            });
            await waitFor(() => expect(hook.result.current.isLoading).toBe(true));
            return {
                result: hook.result,
                callbacks: () => streamCallbacks as ChatStreamCallbacks,
            };
        };

        const replyFromA = {
            conversation_id: 1,
            message: { role: 'assistant' as const, content: 'resposta A' },
            model: 'm',
            provider: 'p',
        };

        it('ignores deltas and done of the old stream after selecting another conversation', async () => {
            const { result, callbacks } = await startStreamInConversationA();
            mockedGetMessages.mockResolvedValue(storedConversationB);

            await act(async () => {
                await result.current.selectConversation(2);
            });
            act(() => {
                callbacks().onDelta('resposta A');
                callbacks().onDone(replyFromA);
            });

            expect(result.current.conversationId).toBe(2);
            expect(result.current.isLoading).toBe(false);
            expect(result.current.messages.map((message) => message.content)).toEqual([
                'pergunta B',
                'resposta B',
            ]);
        });

        it('allows sending in the new conversation while the old stream is open', async () => {
            const { result } = await startStreamInConversationA();
            mockedGetMessages.mockResolvedValue(storedConversationB);
            await act(async () => {
                await result.current.selectConversation(2);
            });

            act(() => result.current.setInput('nova pergunta'));
            await act(async () => {
                await result.current.send();
            });

            expect(mockedStream).toHaveBeenLastCalledWith(
                { conversationId: 2, message: 'nova pergunta' },
                expect.any(Object)
            );
        });

        it('ignores the old stream after starting a new conversation', async () => {
            const { result, callbacks } = await startStreamInConversationA();

            act(() => result.current.newConversation());
            act(() => {
                callbacks().onDelta('resposta A');
                callbacks().onDone(replyFromA);
            });

            expect(result.current.conversationId).toBeNull();
            expect(result.current.messages).toEqual([]);
            expect(result.current.isLoading).toBe(false);
        });

        it('does not flag failure nor return text to the input when the old stream errors', async () => {
            const { result, callbacks } = await startStreamInConversationA();
            mockedGetMessages.mockResolvedValue(storedConversationB);
            await act(async () => {
                await result.current.selectConversation(2);
            });

            act(() => callbacks().onError({ status: 500 }));

            expect(result.current.chatFailure).toBeNull();
            expect(result.current.input).toBe('');
            expect(result.current.messages).toHaveLength(2);
        });

        it('keeps the last selected conversation when the first load resolves last', async () => {
            let resolveFirstLoad: (messages: unknown[]) => void = () => {};
            mockedGetMessages
                .mockImplementationOnce(
                    () =>
                        new Promise((resolve) => {
                            resolveFirstLoad = resolve;
                        })
                )
                .mockResolvedValueOnce(storedConversationB);
            const { result } = renderHook(() => useAssistantChat());
            await waitFor(() => expect(mockedList).toHaveBeenCalled());

            let firstSelection: Promise<void> = Promise.resolve();
            act(() => {
                firstSelection = result.current.selectConversation(1);
            });
            await act(async () => {
                await result.current.selectConversation(2);
            });
            await act(async () => {
                resolveFirstLoad([
                    { id: 1, role: 'user', content: 'pergunta A', status: 'ok', created_at: '' },
                ]);
                await firstSelection;
            });

            expect(result.current.conversationId).toBe(2);
            expect(result.current.messages).toHaveLength(2);
        });

        it('gives server messages a stable key derived from their id', async () => {
            mockedGetMessages.mockResolvedValue(storedConversationB);
            const { result } = renderHook(() => useAssistantChat());
            await waitFor(() => expect(mockedList).toHaveBeenCalled());

            await act(async () => {
                await result.current.selectConversation(2);
            });

            expect(result.current.messages.map((message) => message.localKey)).toEqual([
                'server-11',
                'server-12',
            ]);
        });
    });
});
