import { Alert, Chip, FormControlLabel, Switch, TextField } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { SettingsUpdateGroups } from '@/service/configuration';
import {
    isScanIntervalHoursValid,
    maxScanIntervalHours,
    minScanIntervalHours,
} from './scanIntervalHours';
import IndexingPendingStages from './IndexingPendingStages';
import IndexingScanStatus from './IndexingScanStatus';
import ReindexScopeAction from './ReindexScopeAction';
import SettingsSaveStatus from './SettingsSaveStatus';
import type { SettingsGroupSaveStatus } from './useSettingsAutoSave';
import styles from './SettingsScreen.module.css';

type IndexingValues = SettingsUpdateGroups['indexing'];

type BooleanIndexingField = 'extract_metadata' | 'generate_previews' | 'index_document_text';

type IndexingSettingsSectionProps = {
    className?: string;
    indexing: IndexingValues;
    isWorkersEnabled: boolean;
    isDisabled: boolean;
    saveStatus?: SettingsGroupSaveStatus;
    saveErrorMessage?: string;
    scanIntervalErrorMessage?: string;
    onChange: <Key extends keyof IndexingValues>(field: Key, value: IndexingValues[Key]) => void;
    onTextChange: <Key extends keyof IndexingValues>(
        field: Key,
        value: IndexingValues[Key]
    ) => void;
    onTextBlur: () => void;
};

const booleanPreferences: {
    field: BooleanIndexingField;
    labelKey: string;
    effectKey: string;
}[] = [
    {
        field: 'extract_metadata',
        labelKey: 'SETTINGS_INDEXING_EXTRACT_METADATA',
        effectKey: 'SETTINGS_INDEXING_EXTRACT_METADATA_EFFECT',
    },
    {
        field: 'generate_previews',
        labelKey: 'SETTINGS_INDEXING_GENERATE_PREVIEWS',
        effectKey: 'SETTINGS_INDEXING_GENERATE_PREVIEWS_EFFECT',
    },
    {
        field: 'index_document_text',
        labelKey: 'SETTINGS_INDEXING_INDEX_DOCUMENT_TEXT',
        effectKey: 'SETTINGS_INDEXING_INDEX_DOCUMENT_TEXT_EFFECT',
    },
];

const IndexingSettingsSection = ({
    className,
    indexing,
    isWorkersEnabled,
    isDisabled,
    saveStatus = 'idle',
    saveErrorMessage,
    scanIntervalErrorMessage,
    onChange,
    onTextChange,
    onTextBlur,
}: IndexingSettingsSectionProps) => {
    const { t } = useI18n();
    const isIntervalInvalid = !isScanIntervalHoursValid(indexing.scan_interval_hours);

    return (
        <section className={className}>
            <div className={styles.panelHeader}>
                <div className={styles.panelTitleRow}>
                    <h2 className={styles.panelTitle}>{t('SETTINGS_SECTION_INDEXING')}</h2>
                    <SettingsSaveStatus status={saveStatus} />
                </div>
                <p className={styles.panelDescription}>
                    {t('SETTINGS_SECTION_INDEXING_DESCRIPTION')}
                </p>
            </div>
            <IndexingScanStatus />
            <IndexingPendingStages />
            {saveErrorMessage ? <Alert severity="error">{saveErrorMessage}</Alert> : null}
            <div className={styles.summary}>
                {booleanPreferences.map(({ field, labelKey }) => (
                    <Chip
                        key={field}
                        label={t(labelKey)}
                        variant={indexing[field] ? 'filled' : 'outlined'}
                    />
                ))}
            </div>
            {booleanPreferences.map(({ field, labelKey, effectKey }) => (
                <div key={field}>
                    <FormControlLabel
                        control={
                            <Switch
                                checked={indexing[field]}
                                onChange={(_, isChecked) => onChange(field, isChecked)}
                                disabled={isDisabled}
                            />
                        }
                        label={t(labelKey)}
                    />
                    <p className={styles.panelDescription}>{t(effectKey)}</p>
                </div>
            ))}
            <TextField
                fullWidth
                type="number"
                label={t('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS')}
                value={
                    Number.isNaN(indexing.scan_interval_hours) ? '' : indexing.scan_interval_hours
                }
                onChange={(event) =>
                    onTextChange(
                        'scan_interval_hours',
                        event.target.value === '' ? Number.NaN : Number(event.target.value)
                    )
                }
                onBlur={onTextBlur}
                disabled={isDisabled}
                error={isIntervalInvalid || scanIntervalErrorMessage !== undefined}
                helperText={
                    scanIntervalErrorMessage ??
                    (isIntervalInvalid
                        ? t('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS_INVALID', {
                              min: String(minScanIntervalHours),
                              max: String(maxScanIntervalHours),
                          })
                        : t('SETTINGS_INDEXING_SCAN_INTERVAL_HOURS_EFFECT'))
                }
                slotProps={{
                    htmlInput: { min: minScanIntervalHours, max: maxScanIntervalHours },
                }}
            />
            <ReindexScopeAction
                scope={{ scope: 'all' }}
                actionLabelKey="SETTINGS_REINDEX_ALL"
                confirmTitleKey="SETTINGS_REINDEX_ALL_TITLE"
                confirmMessageKey="SETTINGS_REINDEX_ALL_MESSAGE"
            />
            <Alert severity={isWorkersEnabled ? 'success' : 'warning'}>
                {isWorkersEnabled
                    ? t('SETTINGS_INDEXING_WORKERS_ON')
                    : t('SETTINGS_INDEXING_WORKERS_OFF')}
            </Alert>
        </section>
    );
};

export default IndexingSettingsSection;
