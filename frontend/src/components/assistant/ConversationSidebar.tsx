import { Box, Button, CircularProgress, IconButton, List, ListItemButton, Typography } from '@mui/material';
import { Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import ErrorState from '@/components/errorState/errorState';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { Conversation } from '@/service/assistant';
import type { ConversationsLoadFailure } from './useAssistantChat';
import styles from './ConversationSidebar.module.css';

interface ConversationSidebarProps {
    conversations: Conversation[];
    isLoading?: boolean;
    loadError?: ConversationsLoadFailure | null;
    onReload?: () => void;
    activeId: number | null;
    onSelect: (id: number) => void;
    onNew: () => void;
    onDelete: (id: number) => void;
}

const ConversationSidebar = ({
    conversations,
    isLoading = false,
    loadError = null,
    onReload,
    activeId,
    onSelect,
    onNew,
    onDelete,
}: ConversationSidebarProps) => {
    const { t } = useI18n();
    const [conversationPendingDeletion, setConversationPendingDeletion] =
        useState<Conversation | null>(null);

    const cancelDeletion = () => setConversationPendingDeletion(null);

    const confirmDeletion = () => {
        if (conversationPendingDeletion) {
            onDelete(conversationPendingDeletion.id);
        }
        setConversationPendingDeletion(null);
    };

    return (
        <Box className={styles.sidebar}>
            <Button
                fullWidth
                variant="outlined"
                startIcon={<Plus size={16} />}
                onClick={onNew}
                className={styles.newButton}
            >
                {t('ASSISTANT_NEW_CONVERSATION')}
            </Button>

            {conversations.length === 0 && isLoading ? (
                <Box className={styles.loading}>
                    <CircularProgress size={20} aria-label={t('ASSISTANT_CONVERSATIONS_LOADING')} />
                </Box>
            ) : conversations.length === 0 && loadError ? (
                <ErrorState
                    title={t('ASSISTANT_CONVERSATIONS_LOAD_ERROR')}
                    backendMessage={loadError.message}
                    onRetry={onReload}
                />
            ) : conversations.length === 0 ? (
                <Typography className={styles.empty}>{t('ASSISTANT_NO_CONVERSATIONS')}</Typography>
            ) : (
                <List className={styles.list} disablePadding>
                    {conversations.map((conversation) => (
                        <ListItemButton
                            key={conversation.id}
                            selected={conversation.id === activeId}
                            onClick={() => onSelect(conversation.id)}
                            className={styles.item}
                        >
                            <span className={styles.title}>
                                {conversation.title || t('ASSISTANT_UNTITLED')}
                            </span>
                            <IconButton
                                size="small"
                                aria-label={t('ASSISTANT_DELETE_CONVERSATION')}
                                onClick={(event) => {
                                    event.stopPropagation();
                                    setConversationPendingDeletion(conversation);
                                }}
                            >
                                <Trash2 size={15} />
                            </IconButton>
                        </ListItemButton>
                    ))}
                </List>
            )}

            <ConfirmDialog
                isOpen={conversationPendingDeletion !== null}
                title={t('ASSISTANT_DELETE_CONFIRM_TITLE')}
                message={t('ASSISTANT_DELETE_CONFIRM_MESSAGE', {
                    title:
                        conversationPendingDeletion?.title || t('ASSISTANT_UNTITLED'),
                })}
                confirmLabel={t('ASSISTANT_DELETE_CONFIRM_ACTION')}
                isDestructive
                onCancel={cancelDeletion}
                onConfirm={confirmDeletion}
            />
        </Box>
    );
};

export default ConversationSidebar;
