import {
    Button,
    Dialog,
    DialogActions,
    DialogContent,
    DialogTitle,
    IconButton,
    Tooltip,
    Typography,
} from '@mui/material';
import { Copy, Eye, EyeOff, Pencil, Trash2 } from 'lucide-react';
import { useState } from 'react';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import type { VaultItemDto } from '@/types/vault';
import styles from './VaultItemDetail.module.css';
import useSecondsUntil from './useSecondsUntil';
import useVaultClipboard from './useVaultClipboard';
import useVaultItemMutations from './useVaultItemMutations';
import useVaultItemSecrets from './useVaultItemSecrets';

type VaultItemDetailDialogProps = {
    item: VaultItemDto;
    onClose: () => void;
    onEdit: (item: VaultItemDto) => void;
};

const maskedPassword = '••••••••••••';

const VaultItemDetailDialog = ({ item, onClose, onEdit }: VaultItemDetailDialogProps) => {
    const { t } = useI18n();
    const formatRelativeDate = useFormatRelativeDate();
    const copyToClipboard = useVaultClipboard();
    const [isConfirmingDelete, setIsConfirmingDelete] = useState(false);
    const {
        revealedPassword,
        revealExpiresAt,
        isFetchingPassword,
        revealPassword,
        hidePassword,
        copyPassword,
    } = useVaultItemSecrets(item.id);
    const secondsUntilHidden = useSecondsUntil(revealExpiresAt);
    const { deleteItem, isDeleting } = useVaultItemMutations({ onDeleted: onClose });
    const isPasswordRevealed = revealedPassword !== undefined;

    return (
        <>
            <Dialog open onClose={onClose} maxWidth="sm" fullWidth>
                <DialogTitle>{item.title}</DialogTitle>
                <DialogContent>
                    <dl className={styles.fields}>
                        <dt>{t('VAULT_FIELD_USERNAME')}</dt>
                        <dd>
                            <span className={styles.value}>{item.username || '—'}</span>
                            {item.username ? (
                                <Tooltip title={t('VAULT_COPY_USERNAME')}>
                                    <IconButton
                                        size="small"
                                        aria-label={t('VAULT_COPY_USERNAME')}
                                        onClick={() =>
                                            void copyToClipboard(
                                                item.username,
                                                t('VAULT_USERNAME_COPIED')
                                            )
                                        }
                                    >
                                        <Copy size={16} />
                                    </IconButton>
                                </Tooltip>
                            ) : null}
                        </dd>
                        <dt>{t('VAULT_FIELD_PASSWORD')}</dt>
                        <dd>
                            <span className={styles.value} data-testid="vault-password-value">
                                {isPasswordRevealed ? revealedPassword : maskedPassword}
                            </span>
                            <Tooltip
                                title={
                                    isPasswordRevealed
                                        ? t('VAULT_HIDE_PASSWORD')
                                        : t('VAULT_REVEAL_PASSWORD')
                                }
                            >
                                <span>
                                    <IconButton
                                        size="small"
                                        aria-label={
                                            isPasswordRevealed
                                                ? t('VAULT_HIDE_PASSWORD')
                                                : t('VAULT_REVEAL_PASSWORD')
                                        }
                                        disabled={isFetchingPassword}
                                        onClick={
                                            isPasswordRevealed
                                                ? hidePassword
                                                : () => void revealPassword()
                                        }
                                    >
                                        {isPasswordRevealed ? (
                                            <EyeOff size={16} />
                                        ) : (
                                            <Eye size={16} />
                                        )}
                                    </IconButton>
                                </span>
                            </Tooltip>
                            <Tooltip title={t('VAULT_COPY_PASSWORD')}>
                                <span>
                                    <IconButton
                                        size="small"
                                        aria-label={t('VAULT_COPY_PASSWORD')}
                                        disabled={isFetchingPassword}
                                        onClick={() => void copyPassword()}
                                    >
                                        <Copy size={16} />
                                    </IconButton>
                                </span>
                            </Tooltip>
                        </dd>
                        {isPasswordRevealed ? (
                            <dd className={styles.hint}>
                                {t('VAULT_PASSWORD_HIDES_IN', {
                                    seconds: String(secondsUntilHidden),
                                })}
                            </dd>
                        ) : null}
                        <dt>{t('VAULT_FIELD_URL')}</dt>
                        <dd>
                            <span className={styles.value}>{item.url || '—'}</span>
                        </dd>
                        <dt>{t('VAULT_FIELD_NOTES')}</dt>
                        <dd>
                            <span className={styles.value}>{item.notes || '—'}</span>
                        </dd>
                    </dl>
                    <Typography variant="caption" color="text.secondary">
                        {t('VAULT_UPDATED_AT', { date: formatRelativeDate(item.updated_at) })}
                    </Typography>
                </DialogContent>
                <DialogActions>
                    <Button
                        color="error"
                        startIcon={<Trash2 size={16} />}
                        disabled={isDeleting}
                        onClick={() => setIsConfirmingDelete(true)}
                    >
                        {t('VAULT_DELETE_ACTION')}
                    </Button>
                    <Button startIcon={<Pencil size={16} />} onClick={() => onEdit(item)}>
                        {t('VAULT_EDIT_ACTION')}
                    </Button>
                    <Button onClick={onClose}>{t('CLOSE')}</Button>
                </DialogActions>
            </Dialog>
            <ConfirmDialog
                isOpen={isConfirmingDelete}
                title={t('VAULT_DELETE_CONFIRM_TITLE')}
                message={t('VAULT_DELETE_CONFIRM_MESSAGE', { title: item.title })}
                confirmLabel={t('VAULT_DELETE_ACTION')}
                isDestructive
                isConfirming={isDeleting}
                onCancel={() => setIsConfirmingDelete(false)}
                onConfirm={() => deleteItem(item.id)}
            />
        </>
    );
};

export default VaultItemDetailDialog;
