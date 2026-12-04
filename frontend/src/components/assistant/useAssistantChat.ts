import { useSnackbar } from 'notistack';
import { useCallback, useEffect, useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import {
    deleteConversation as deleteConversationRequest,
    getConversationMessages,
    listConversations,
    streamChatMessage,
    type ChatFailure,
    type ChatMessage,
    type ChatRequest,
    type Conversation,
    type StoredMessageStatus,
} from '@/service/assistant';

const AI_UNAVAILABLE_STATUS = 503;

export interface DisplayedMessage extends ChatMessage {
    id?: number;
    status?: StoredMessageStatus;
}

const lastUserMessageIndex = (messages: DisplayedMessage[]): number => {
    for (let index = messages.length - 1; index >= 0; index -= 1) {
        if (messages[index]?.role === 'user') {
            return index;
        }
    }
    return -1;
};

const withoutPendingPlaceholder = (messages: DisplayedMessage[]): DisplayedMessage[] => {
    const last = messages[messages.length - 1];
    return last && last.role === 'assistant' && last.content === ''
        ? messages.slice(0, -1)
        : messages;
};

const withoutLastUnsavedQuestion = (messages: DisplayedMessage[]): DisplayedMessage[] => {
    const index = lastUserMessageIndex(messages);
    if (index === -1 || messages[index]?.id !== undefined) {
        return messages;
    }
    return messages.filter((_, position) => position !== index);
};

const withLastQuestionFailed = (
    messages: DisplayedMessage[],
    messageId: number
): DisplayedMessage[] => {
    const index = lastUserMessageIndex(messages);
    if (index === -1) {
        return messages;
    }
    return messages.map((message, position) =>
        position === index ? { ...message, id: messageId, status: 'failed' } : message
    );
};

const withQuestionStatus = (
    messages: DisplayedMessage[],
    messageId: number,
    status: StoredMessageStatus | undefined
): DisplayedMessage[] =>
    messages.map((message) => (message.id === messageId ? { ...message, status } : message));

export interface ConversationsLoadFailure {
    message?: string;
}

export interface AssistantChatState {
    conversations: Conversation[];
    isLoadingConversations: boolean;
    conversationsError: ConversationsLoadFailure | null;
    reloadConversations: () => Promise<void>;
    conversationId: number | null;
    messages: DisplayedMessage[];
    input: string;
    isLoading: boolean;
    chatFailure: ChatFailure | null;
    isAIUnavailable: boolean;
    setInput: (value: string) => void;
    send: () => Promise<void>;
    retryQuestion: (messageId: number) => Promise<void>;
    selectConversation: (id: number) => Promise<void>;
    newConversation: () => void;
    removeConversation: (id: number) => Promise<void>;
}

/**
 * Holds the assistant chat state: the list of stored conversations, the active
 * conversation and its messages. History is persisted on the backend; the
 * client sends only the new message plus the conversation id.
 */
export const useAssistantChat = (): AssistantChatState => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const [conversations, setConversations] = useState<Conversation[]>([]);
    const [conversationId, setConversationId] = useState<number | null>(null);
    const [messages, setMessages] = useState<DisplayedMessage[]>([]);
    const [input, setInput] = useState('');
    const [isLoading, setIsLoading] = useState(false);
    const [chatFailure, setChatFailure] = useState<ChatFailure | null>(null);

    const [isLoadingConversations, setIsLoadingConversations] = useState(true);
    const [conversationsError, setConversationsError] = useState<ConversationsLoadFailure | null>(
        null
    );

    const refreshConversations = useCallback(async () => {
        try {
            const storedConversations = await listConversations();
            setConversations(storedConversations);
            setConversationsError(null);
        } catch (error) {
            setConversationsError({ message: extractBackendErrorMessage(error) });
        } finally {
            setIsLoadingConversations(false);
        }
    }, []);

    const reloadConversations = useCallback(async () => {
        setIsLoadingConversations(true);
        setConversationsError(null);
        await refreshConversations();
    }, [refreshConversations]);

    useEffect(() => {
        const loadInitialConversations = async () => {
            await refreshConversations();
        };
        void loadInitialConversations();
    }, [refreshConversations]);

    const selectConversation = useCallback(async (id: number) => {
        setChatFailure(null);
        try {
            const stored = await getConversationMessages(id);
            setConversationId(id);
            setMessages(stored.map(({ id, role, content, status }) => ({ id, role, content, status })));
        } catch {
            setChatFailure({});
        }
    }, []);

    const newConversation = useCallback(() => {
        setConversationId(null);
        setMessages([]);
        setChatFailure(null);
    }, []);

    const removeConversation = useCallback(
        async (id: number) => {
            try {
                await deleteConversationRequest(id);
            } catch (error) {
                enqueueSnackbar(extractBackendErrorMessage(error) ?? t('ASSISTANT_DELETE_ERROR'), {
                    variant: 'error',
                });
                return;
            }
            if (id === conversationId) {
                setConversationId(null);
                setMessages([]);
            }
            enqueueSnackbar(t('ASSISTANT_DELETE_SUCCESS'), { variant: 'success' });
            await refreshConversations();
        },
        [conversationId, enqueueSnackbar, refreshConversations, t]
    );

    const streamReply = useCallback(
        async (request: ChatRequest, onQuestionFailed: (failure: ChatFailure) => void) => {
            setMessages((current) => [...current, { role: 'assistant', content: '' }]);
            setIsLoading(true);
            setChatFailure(null);

            let streamed = '';
            const replaceLast = (message: DisplayedMessage) => {
                setMessages((current) => {
                    const next = [...current];
                    next[next.length - 1] = message;
                    return next;
                });
            };

            await streamChatMessage(request, {
                onDelta: (delta) => {
                    streamed += delta;
                    replaceLast({ role: 'assistant', content: streamed });
                },
                onDone: (response) => {
                    replaceLast(response.message);
                    setConversationId(response.conversation_id);
                    setIsLoading(false);
                    if (request.conversationId === null) {
                        void refreshConversations();
                    }
                },
                onError: (failure) => {
                    setMessages(withoutPendingPlaceholder);
                    onQuestionFailed(failure);
                    setChatFailure(failure);
                    setIsLoading(false);
                },
            });
        },
        [refreshConversations]
    );

    const send = useCallback(async () => {
        const content = input.trim();
        if (content === '' || isLoading) {
            return;
        }

        setMessages((current) => [...current, { role: 'user', content }]);
        setInput('');

        await streamReply({ conversationId, message: content }, (failure) => {
            if (failure.messageId === undefined) {
                setInput(content);
                setMessages(withoutLastUnsavedQuestion);
                return;
            }
            const savedMessageId = failure.messageId;
            setMessages((current) => withLastQuestionFailed(current, savedMessageId));
            if (conversationId === null && failure.conversationId !== undefined) {
                setConversationId(failure.conversationId);
                void refreshConversations();
            }
        });
    }, [input, isLoading, conversationId, refreshConversations, streamReply]);

    const retryQuestion = useCallback(
        async (messageId: number) => {
            if (conversationId === null || isLoading) {
                return;
            }

            setMessages((current) => withQuestionStatus(current, messageId, undefined));

            await streamReply(
                { conversationId, message: '', retryMessageId: messageId },
                () => setMessages((current) => withQuestionStatus(current, messageId, 'failed'))
            );
        },
        [conversationId, isLoading, streamReply]
    );

    return {
        conversations,
        isLoadingConversations,
        conversationsError,
        reloadConversations,
        conversationId,
        messages,
        input,
        isLoading,
        chatFailure,
        isAIUnavailable: chatFailure?.status === AI_UNAVAILABLE_STATUS,
        setInput,
        send,
        retryQuestion,
        selectConversation,
        newConversation,
        removeConversation,
    };
};

export default useAssistantChat;
