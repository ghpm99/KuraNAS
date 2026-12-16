import { Button, TextField } from '@mui/material';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultScreen.module.css';

type VaultRecoveryCodeFormProps = {
    isDisabled: boolean;
    onSubmit: (recoveryCode: string) => void;
};

/** Recovery-code entry; remount it (via `key`) to clear the typed code after a failed attempt. */
const VaultRecoveryCodeForm = ({ isDisabled, onSubmit }: VaultRecoveryCodeFormProps) => {
    const { t } = useI18n();
    const [recoveryCode, setRecoveryCode] = useState('');
    const inputRef = useRef<HTMLInputElement>(null);

    useEffect(() => {
        inputRef.current?.focus();
    }, []);

    const submitRecoveryCode = (event: FormEvent) => {
        event.preventDefault();
        onSubmit(recoveryCode.trim());
    };

    return (
        <form onSubmit={submitRecoveryCode} className={styles.recoveryForm}>
            <TextField
                value={recoveryCode}
                onChange={(event) => setRecoveryCode(event.target.value)}
                label={t('VAULT_RECOVERY_CODE_LABEL')}
                placeholder="xxxx-xxxx"
                disabled={isDisabled}
                inputRef={inputRef}
                autoComplete="off"
                fullWidth
            />
            <Button
                type="submit"
                variant="contained"
                disabled={isDisabled || recoveryCode.trim() === ''}
            >
                {t('VAULT_UNLOCK_ACTION')}
            </Button>
        </form>
    );
};

export default VaultRecoveryCodeForm;
