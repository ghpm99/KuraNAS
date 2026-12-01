import type { KeyboardEvent } from 'react';
import { Box, CircularProgress, IconButton, TextField, Typography } from '@mui/material';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import { Send } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';
import useAssistantChat from './useAssistantChat';
import ConversationSidebar from './ConversationSidebar';
import styles from './ChatScreen.module.css';

const ChatScreen = () => {
    const { t } = useI18n();
    const {
        conversations,
        conversationId,
        messages,
        input,
        isLoading,
        hasError,
        setInput,
        send,
        selectConversation,
        newConversation,
        removeConversation,
    } = useAssistantChat();

    const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
        if (event.key === 'Enter' && !event.shiftKey) {
            event.preventDefault();
            void send();
        }
    };

    const isEmpty = messages.length === 0 && !isLoading;
    const canSend = !isLoading && input.trim() !== '';

    return (
        <PageContainer>
            <PageHeader title={t('ASSISTANT_TITLE')} subtitle={t('ASSISTANT_SUBTITLE')} />
            <Box className={styles.layout}>
                <ConversationSidebar
                    conversations={conversations}
                    activeId={conversationId}
                    onSelect={(id) => void selectConversation(id)}
                    onNew={newConversation}
                    onDelete={(id) => void removeConversation(id)}
                />

                <Box className={styles.container}>
                    <Box className={styles.messages} data-testid="assistant-messages">
                        {isEmpty ? (
                            <Typography className={styles.empty}>{t('ASSISTANT_EMPTY')}</Typography>
                        ) : (
                            messages.map((message, index) => {
                                const isPending =
                                    message.role === 'assistant' && message.content === '';
                                return (
                                    <Box
                                        key={`${index}-${message.role}`}
                                        className={
                                            message.role === 'user'
                                                ? styles.userRow
                                                : styles.assistantRow
                                        }
                                    >
                                        {isPending ? (
                                            <Box className={`${styles.bubble} ${styles.thinking}`}>
                                                <CircularProgress size={14} />
                                                <span>{t('ASSISTANT_THINKING')}</span>
                                            </Box>
                                        ) : (
                                            <Box className={styles.bubble}>{message.content}</Box>
                                        )}
                                    </Box>
                                );
                            })
                        )}
                    </Box>

                    {hasError && (
                        <Typography role="alert" className={styles.error}>
                            {t('ASSISTANT_ERROR')}
                        </Typography>
                    )}

                    <Box className={styles.inputRow}>
                        <TextField
                            fullWidth
                            multiline
                            maxRows={4}
                            value={input}
                            onChange={(event) => setInput(event.target.value)}
                            onKeyDown={handleKeyDown}
                            placeholder={t('ASSISTANT_PLACEHOLDER')}
                            slotProps={{
                                htmlInput: { 'aria-label': t('ASSISTANT_PLACEHOLDER') },
                            }}
                        />
                        <IconButton
                            aria-label={t('ASSISTANT_SEND')}
                            color="primary"
                            onClick={() => void send()}
                            disabled={!canSend}
                        >
                            <Send size={20} />
                        </IconButton>
                    </Box>
                </Box>
            </Box>
        </PageContainer>
    );
};

export default ChatScreen;
