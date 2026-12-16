import { InputAdornment, TextField } from '@mui/material';
import { Search } from 'lucide-react';
import useI18n from '@/components/i18n/provider/i18nContext';

type VaultSearchFieldProps = {
    value: string;
    onChange: (typedText: string) => void;
};

const VaultSearchField = ({ value, onChange }: VaultSearchFieldProps) => {
    const { t } = useI18n();

    return (
        <TextField
            size="small"
            type="search"
            value={value}
            onChange={(event) => onChange(event.target.value)}
            placeholder={t('VAULT_SEARCH_PLACEHOLDER')}
            slotProps={{
                htmlInput: { 'aria-label': t('VAULT_SEARCH_PLACEHOLDER') },
                input: {
                    startAdornment: (
                        <InputAdornment position="start">
                            <Search size={16} aria-hidden="true" />
                        </InputAdornment>
                    ),
                },
            }}
            fullWidth
        />
    );
};

export default VaultSearchField;
