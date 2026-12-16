import { Button, FormControlLabel, Slider, Stack, Switch, Typography } from '@mui/material';
import { RefreshCw } from 'lucide-react';
import { useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import styles from './VaultItemForm.module.css';
import {
    defaultPasswordLength,
    generatePassword,
    maxPasswordLength,
    minPasswordLength,
} from './generatePassword';

type VaultPasswordGeneratorProps = {
    onUsePassword: (password: string) => void;
};

const VaultPasswordGenerator = ({ onUsePassword }: VaultPasswordGeneratorProps) => {
    const { t } = useI18n();
    const [length, setLength] = useState(defaultPasswordLength);
    const [includeSymbols, setIncludeSymbols] = useState(true);
    const [generatedPassword, setGeneratedPassword] = useState(() =>
        generatePassword(defaultPasswordLength, true)
    );

    const changeLength = (nextLength: number) => {
        setLength(nextLength);
        setGeneratedPassword(generatePassword(nextLength, includeSymbols));
    };

    const changeIncludeSymbols = (nextIncludeSymbols: boolean) => {
        setIncludeSymbols(nextIncludeSymbols);
        setGeneratedPassword(generatePassword(length, nextIncludeSymbols));
    };

    return (
        <section className={styles.generator} aria-label={t('VAULT_GENERATOR_TITLE')}>
            <Typography variant="subtitle2">{t('VAULT_GENERATOR_TITLE')}</Typography>
            <code className={styles.generatedPassword} data-testid="vault-generated-password">
                {generatedPassword}
            </code>
            <Typography variant="caption" id="vault-generator-length-label">
                {t('VAULT_GENERATOR_LENGTH', { count: String(length) })}
            </Typography>
            <Slider
                value={length}
                min={minPasswordLength}
                max={maxPasswordLength}
                onChange={(_event, nextLength) => changeLength(nextLength as number)}
                aria-labelledby="vault-generator-length-label"
            />
            <FormControlLabel
                control={
                    <Switch
                        checked={includeSymbols}
                        onChange={(event) => changeIncludeSymbols(event.target.checked)}
                    />
                }
                label={t('VAULT_GENERATOR_SYMBOLS')}
            />
            <Stack direction="row" spacing={1}>
                <Button
                    size="small"
                    variant="outlined"
                    startIcon={<RefreshCw size={16} />}
                    onClick={() => setGeneratedPassword(generatePassword(length, includeSymbols))}
                >
                    {t('VAULT_GENERATOR_AGAIN')}
                </Button>
                <Button
                    size="small"
                    variant="contained"
                    onClick={() => onUsePassword(generatedPassword)}
                >
                    {t('VAULT_GENERATOR_USE')}
                </Button>
            </Stack>
        </section>
    );
};

export default VaultPasswordGenerator;
