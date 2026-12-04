import { useSnackbar } from 'notistack';
import { useCallback, useEffect, useRef, useState } from 'react';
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
    localKey: string;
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

const withoutEmptyMessage = (
    messages: DisplayedMessage[],
    localKey: string
): DisplayedMessage[] =>
    messages.filter((message) => message.localKey !== localKey || message.content !== '');

const withMessageReplaced = (
    messages: DisplayedMessage[],
    localKey: string,
    replacement: DisplayedMessage
): DisplayedMessage[] =>
    messages.map((message) => (message.localKey === localKey ? replacement : message));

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
    const currentViewRef = useRef(0);
    const nextLocalKeyRef = useRef(0);

    const createLocalKey = useCallback(() => {
        nextLocalKeyRef.current += 1;
        return `local-${nextLocalKeyRef.current}`;
    }, []);

    const leaveCurrentView = useCallback(() => {
        currentViewRef.current += 1;
        setIsLoading(false);
        setChatFailure(null);
        return currentViewRef.current;
    }, []);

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

    const selectConversation = useCallback(
        async (id: number) => {
            const openedView = leaveCurrentView();
            try {
                const stored = await getConversationMessages(id);
                if (openedView !== currentViewRef.current) {
                    return;
                }
                setConversationId(id);
                setMessages(
                    stored.map(({ id: messageId, role, content, status }) => ({
                        localKey: `server-${messageId}`,
                        id: messageId,
                        role,
                        content,
                        status,
                    }))
                );
            } catch {
                if (openedView === currentViewRef.current) {
                    setChatFailure({});
                }
            }
        },
        [leaveCurrentView]
    );

    const newConversation = useCallback(() => {
        leaveCurrentView();
        setConversationId(null);
        setMessages([]);
    }, [leaveCurrentView]);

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
            const streamView = currentViewRef.current;
            const isStreamViewCurrent = () => streamView === currentViewRef.current;
            const placeholderKey = createLocalKey();

            setMessages((current) => [
                ...current,
                { localKey: placeholderKey, role: 'assistant', content: '' },
            ]);
            setIsLoading(true);
            setChatFailure(null);

            let streamed = '';

            await streamChatMessage(request, {
                onDelta: (delta) => {
                    if (!isStreamViewCurrent()) {
                        return;
                    }
                    streamed += delta;
                    const partialReply: DisplayedMessage = {
                        localKey: placeholderKey,
                        role: 'assistant',
                        content: streamed,
                    };
                    setMessages((current) => withMessageReplaced(current, placeholderKey, partialReply));
                },
                onDone: (response) => {
                    if (request.conversationId === null) {
                        void refreshConversations();
                    }
                    if (!isStreamViewCurrent()) {
                        return;
                    }
                    const finalReply: DisplayedMessage = {
                        ...response.message,
                        localKey: placeholderKey,
                    };
                    setMessages((current) => withMessageReplaced(current, placeholderKey, finalReply));
                    setConversationId(response.conversation_id);
                    setIsLoading(false);
                },
                onError: (failure) => {
                    if (request.conversationId === null && failure.conversationId !== undefined) {
                        void refreshConversations();
                    }
                    if (!isStreamViewCurrent()) {
                        return;
                    }
                    setMessages((current) => withoutEmptyMessage(current, placeholderKey));
                    onQuestionFailed(failure);
                    setChatFailure(failure);
                    setIsLoading(false);
                },
            });
        },
        [createLocalKey, refreshConversations]
    );

    const send = useCallback(async () => {
        const content = input.trim();
        if (content === '' || isLoading) {
            return;
        }

        const questionKey = createLocalKey();
        setMessages((current) => [...current, { localKey: questionKey, role: 'user', content }]);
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
            }
        });
    }, [input, isLoading, conversationId, createLocalKey, streamReply]);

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
