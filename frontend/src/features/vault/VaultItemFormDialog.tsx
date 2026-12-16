import {
    Alert,
    Button,
    Dialog,
    DialogActions,
    DialogContent,
    DialogTitle,
    IconButton,
    InputAdornment,
    TextField,
} from '@mui/material';
import { Dices, Eye, EyeOff } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import type { VaultItemDto } from '@/types/vault';
import styles from './VaultItemForm.module.css';
import VaultPasswordGenerator from './VaultPasswordGenerator';
import { isVaultLockedError } from './vaultErrors';
import { buildItemInputFromDraft, type VaultItemDraft } from './vaultItemDraft';
import type { VaultItemEditorState } from './useVaultItemEditor';
import useVaultItemMutations from './useVaultItemMutations';

type VaultItemFormDialogProps = {
    editorState: VaultItemEditorState;
    onChangeDraft: (draftChanges: Partial<VaultItemDraft>) => void;
    onSaved: (item: VaultItemDto) => void;
    onClose: () => void;
};

const VaultItemFormDialog = ({
    editorState,
    onChangeDraft,
    onSaved,
    onClose,
}: VaultItemFormDialogProps) => {
    const { t } = useI18n();
    const { editedItemId, draft } = editorState;
    const isEditing = editedItemId !== undefined;
    const [isPasswordVisible, setIsPasswordVisible] = useState(false);
    const [isGeneratorOpen, setIsGeneratorOpen] = useState(false);
    const [hasTriedToSave, setHasTriedToSave] = useState(false);
    const { createItem, updateItem, isSaving, saveError } = useVaultItemMutations({ onSaved });

    const isTitleMissing = draft.title.trim() === '';
    const serverErrorMessage =
        saveError && !isVaultLockedError(saveError)
            ? (extractBackendErrorMessage(saveError) ?? t('VAULT_ITEM_SAVE_FAILED'))
            : undefined;

    const submitDraft = (event: FormEvent) => {
        event.preventDefault();
        setHasTriedToSave(true);
        if (isTitleMissing) return;
        const itemInput = buildItemInputFromDraft(draft);
        if (isEditing) updateItem({ itemId: editedItemId, itemInput });
        else createItem(itemInput);
    };

    const applyGeneratedPassword = (generatedPassword: string) => {
        onChangeDraft({ password: generatedPassword });
        setIsPasswordVisible(true);
        setIsGeneratorOpen(false);
    };

    return (
        <Dialog open onClose={onClose} maxWidth="sm" fullWidth>
            <form onSubmit={submitDraft} noValidate>
                <DialogTitle>
                    {isEditing ? t('VAULT_FORM_EDIT_TITLE') : t('VAULT_FORM_CREATE_TITLE')}
                </DialogTitle>
                <DialogContent>
                    <div className={styles.fields}>
                        {serverErrorMessage ? (
                            <Alert severity="error" role="alert">
                                {serverErrorMessage}
                            </Alert>
                        ) : null}
                        <TextField
                            label={t('VAULT_FIELD_TITLE')}
                            value={draft.title}
                            onChange={(event) => onChangeDraft({ title: event.target.value })}
                            required
                            error={hasTriedToSave && isTitleMissing}
                            helperText={
                                hasTriedToSave && isTitleMissing
                                    ? t('VAULT_FORM_TITLE_REQUIRED')
                                    : ''
                            }
                            autoComplete="off"
                            fullWidth
                        />
                        <TextField
                            label={t('VAULT_FIELD_USERNAME')}
                            value={draft.username}
                            onChange={(event) => onChangeDraft({ username: event.target.value })}
                            autoComplete="off"
                            fullWidth
                        />
                        <TextField
                            label={t('VAULT_FIELD_PASSWORD')}
                            type={isPasswordVisible ? 'text' : 'password'}
                            value={draft.password}
                            onChange={(event) => onChangeDraft({ password: event.target.value })}
                            helperText={isEditing ? t('VAULT_FORM_PASSWORD_KEEP_HINT') : ''}
                            autoComplete="new-password"
                            fullWidth
                            slotProps={{
                                input: {
                                    endAdornment: (
                                        <InputAdornment position="end">
                                            <IconButton
                                                size="small"
                                                aria-label={
                                                    isPasswordVisible
                                                        ? t('VAULT_HIDE_PASSWORD')
                                                        : t('VAULT_SHOW_PASSWORD')
                                                }
                                                onClick={() =>
                                                    setIsPasswordVisible((isVisible) => !isVisible)
                                                }
                                            >
                                                {isPasswordVisible ? (
                                                    <EyeOff size={16} />
                                                ) : (
                                                    <Eye size={16} />
                                                )}
                                            </IconButton>
                                        </InputAdornment>
                                    ),
                                },
                            }}
                        />
                        <div>
                            <Button
                                size="small"
                                variant="outlined"
                                startIcon={<Dices size={16} />}
                                onClick={() => setIsGeneratorOpen((isOpen) => !isOpen)}
                            >
                                {t('VAULT_GENERATE_PASSWORD')}
                            </Button>
                        </div>
                        {isGeneratorOpen ? (
                            <VaultPasswordGenerator onUsePassword={applyGeneratedPassword} />
                        ) : null}
                        <TextField
                            label={t('VAULT_FIELD_URL')}
                            value={draft.url}
                            onChange={(event) => onChangeDraft({ url: event.target.value })}
                            autoComplete="off"
                            fullWidth
                        />
                        <TextField
                            label={t('VAULT_FIELD_NOTES')}
                            value={draft.notes}
                            onChange={(event) => onChangeDraft({ notes: event.target.value })}
                            multiline
                            minRows={3}
                            fullWidth
                        />
                    </div>
                </DialogContent>
                <DialogActions>
                    <Button onClick={onClose} disabled={isSaving}>
                        {t('ACTION_CANCEL')}
                    </Button>
                    <Button type="submit" variant="contained" disabled={isSaving}>
                        {t('VAULT_FORM_SAVE')}
                    </Button>
                </DialogActions>
            </form>
        </Dialog>
    );
};

export default VaultItemFormDialog;
