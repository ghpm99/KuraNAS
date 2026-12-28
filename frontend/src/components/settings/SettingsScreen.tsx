import { appRoutes } from '@/app/routes';
import {
    Alert,
    Button,
    Chip,
    FormControl,
    InputLabel,
    MenuItem,
    Select,
    Switch,
    FormControlLabel,
    TextField,
} from '@mui/material';
import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import AccessControlSettingsSection from './AccessControlSettingsSection';
import AIProvidersSettingsSection from './AIProvidersSettingsSection';
import ImageClassificationBackfill from './ImageClassificationBackfill';
import AutoShutdownSettingsSection from './AutoShutdownSettingsSection';
import BackupSettingsSection from './BackupSettingsSection';
import EmailSettingsSection from './EmailSettingsSection';
import IndexingSettingsSection from './IndexingSettingsSection';
import LibrarySettingsSection from './LibrarySettingsSection';
import WatchFoldersSettingsSection from './WatchFoldersSettingsSection';
import SystemMonitorSettingsSection from './SystemMonitorSettingsSection';
import StorageRootsSettingsSection from './StorageRootsSettingsSection';
import TieringSettingsSection from './TieringSettingsSection';
import VacuumCloudSettingsSection from './VacuumCloudSettingsSection';
import VacuumSettingsSection from './VacuumSettingsSection';
import WebDAVSettingsSection from './WebDAVSettingsSection';
import YtDlpSettingsSection from './YtDlpSettingsSection';
import SettingsGroupSection from './SettingsGroupSection';
import IndexingScanStatus from './IndexingScanStatus';
import IndexingPendingStages from './IndexingPendingStages';
import SettingsFieldError from './SettingsFieldError';
import SettingsSectionAnchor from './SettingsSectionAnchor';
import SettingsIndex from './SettingsIndex';
import TrashSettingsSection from './TrashSettingsSection';
import AboutSettingsSection from './AboutSettingsSection';
import UpdateSettingsSection from './UpdateSettingsSection';
import {
    getSettingsSectionsOfGroup,
    settingsGroups,
    type SettingsSectionId,
} from './settingsSections';
import useSettingsScreen from './useSettingsScreen';
import { useSettingsSearch } from './useSettingsSearch';
import { useSettingsHashScroll } from './useSettingsHashScroll';
import styles from './SettingsScreen.module.css';

const SettingsScreen = () => {
    const {
        t,
        settings,
        values,
        isLoading,
        isSettingsUnavailable,
        loadError,
        retryLoad,
        languageOptions,
        accentOptions,
        themeModeOptions,
        slideshowOptions,
        changeField,
        changeTextField,
        flushGroup,
        getSaveStatus,
        getGroupError,
        getFieldError,
    } = useSettingsScreen();

    const search = useSettingsSearch();

    useSettingsHashScroll();

    const disableActions = isLoading;

    const sectionContents: Record<SettingsSectionId, ReactNode> = {
        'storage-roots': (
            <>
                <StorageRootsSettingsSection className={styles.panel} />
            </>
        ),

        backup: (
            <>
                <BackupSettingsSection className={styles.panel} />
            </>
        ),

        tiering: (
            <>
                <TieringSettingsSection className={styles.panel} />
            </>
        ),

        'auto-shutdown': (
            <>
                <AutoShutdownSettingsSection className={styles.panel} />
            </>
        ),

        'access-control': (
            <>
                <AccessControlSettingsSection className={styles.panel} />
            </>
        ),

        webdav: (
            <>
                <WebDAVSettingsSection className={styles.panel} />
            </>
        ),

        libraries: (
            <>
                <LibrarySettingsSection className={styles.panel} />
            </>
        ),

        'watch-folders': (
            <>
                <WatchFoldersSettingsSection className={styles.panel} />
            </>
        ),

        'ai-providers': (
            <>
                <AIProvidersSettingsSection className={styles.panel} />
            </>
        ),

        'yt-dlp': (
            <>
                <YtDlpSettingsSection className={styles.panel} />
            </>
        ),

        email: (
            <>
                <EmailSettingsSection className={styles.panel} />
            </>
        ),

        vacuum: (
            <>
                <VacuumSettingsSection className={styles.panel} />
            </>
        ),

        'vacuum-cloud': (
            <>
                <VacuumCloudSettingsSection className={styles.panel} />
            </>
        ),

        indexing: (
            <>
                {isSettingsUnavailable ? (
                    <SettingsGroupSection
                        title={t('SETTINGS_SECTION_INDEXING')}
                        description={t('SETTINGS_SECTION_INDEXING_DESCRIPTION')}
                        isUnavailable
                        loadError={loadError}
                        onRetry={retryLoad}
                        independentContent={
                            <>
                                <IndexingScanStatus />
                                <IndexingPendingStages />
                            </>
                        }
                    >
                        {null}
                    </SettingsGroupSection>
                ) : (
                    <IndexingSettingsSection
                        className={styles.panel}
                        indexing={values.indexing}
                        isWorkersEnabled={settings.indexing.workers_enabled}
                        isDisabled={disableActions}
                        saveStatus={getSaveStatus('indexing')}
                        saveErrorMessage={getGroupError('indexing')}
                        scanIntervalErrorMessage={getFieldError('indexing', 'scan_interval_hours')}
                        onChange={(field, value) => changeField('indexing', field, value)}
                        onTextChange={(field, value) => changeTextField('indexing', field, value)}
                        onTextBlur={() => flushGroup('indexing')}
                    />
                )}
            </>
        ),

        captures: (
            <>
                <SettingsGroupSection
                    title={t('SETTINGS_SECTION_CAPTURES')}
                    saveStatus={getSaveStatus('captures')}
                    saveErrorMessage={getGroupError('captures')}
                    description={t('SETTINGS_SECTION_CAPTURES_DESCRIPTION')}
                    isUnavailable={isSettingsUnavailable}
                    loadError={loadError}
                    onRetry={retryLoad}
                >
                    <TextField
                        fullWidth
                        label={t('SETTINGS_CAPTURES_SAVE_PATH')}
                        value={values.captures?.save_path ?? ''}
                        onChange={(event) =>
                            changeTextField('captures', 'save_path', event.target.value)
                        }
                        onBlur={() => flushGroup('captures')}
                        error={getFieldError('captures', 'save_path') !== undefined}
                        helperText={getFieldError('captures', 'save_path')}
                        placeholder={settings.captures?.default_path ?? ''}
                        disabled={disableActions}
                    />
                    <p className={styles.hint}>
                        {t('SETTINGS_CAPTURES_DEFAULT_PATH', {
                            path: settings.captures?.default_path || '-',
                        })}
                    </p>
                    {(settings.captures?.storage_roots ?? []).length > 0 ? (
                        <div className={styles.summary}>
                            {settings.captures.storage_roots.map((root) => (
                                <Chip key={root} label={root} variant="outlined" />
                            ))}
                        </div>
                    ) : null}
                    <Alert severity="warning">{t('SETTINGS_CAPTURES_OUTSIDE_ROOTS_HELP')}</Alert>
                </SettingsGroupSection>
            </>
        ),

        ai: (
            <>
                <SettingsGroupSection
                    title={t('SETTINGS_SECTION_AI')}
                    saveStatus={getSaveStatus('ai')}
                    saveErrorMessage={getGroupError('ai')}
                    description={t('SETTINGS_SECTION_AI_DESCRIPTION')}
                    isUnavailable={isSettingsUnavailable}
                    loadError={loadError}
                    onRetry={retryLoad}
                >
                    <div className={styles.summary}>
                        <Chip
                            label={t('SETTINGS_AI_IMAGE_CLASSIFICATION')}
                            variant={values.ai.image_classification ? 'filled' : 'outlined'}
                        />
                    </div>
                    <FormControlLabel
                        control={
                            <Switch
                                checked={values.ai.image_classification}
                                onChange={(_, checked) =>
                                    changeField('ai', 'image_classification', checked)
                                }
                                disabled={disableActions}
                            />
                        }
                        label={t('SETTINGS_AI_IMAGE_CLASSIFICATION')}
                    />
                    <SettingsFieldError message={getFieldError('ai', 'image_classification')} />
                    <Alert severity="info">{t('SETTINGS_AI_IMAGE_CLASSIFICATION_HELP')}</Alert>
                    <ImageClassificationBackfill
                        disabled={!values.ai.image_classification || disableActions}
                    />
                </SettingsGroupSection>
            </>
        ),

        players: (
            <>
                <SettingsGroupSection
                    title={t('SETTINGS_SECTION_PLAYERS')}
                    saveStatus={getSaveStatus('players')}
                    saveErrorMessage={getGroupError('players')}
                    description={t('SETTINGS_SECTION_PLAYERS_DESCRIPTION')}
                    isUnavailable={isSettingsUnavailable}
                    loadError={loadError}
                    onRetry={retryLoad}
                >
                    <FormControlLabel
                        control={
                            <Switch
                                checked={values.players.remember_music_queue}
                                onChange={(_, checked) =>
                                    changeField('players', 'remember_music_queue', checked)
                                }
                                disabled={disableActions}
                            />
                        }
                        label={t('SETTINGS_PLAYERS_REMEMBER_MUSIC_QUEUE')}
                    />
                    <SettingsFieldError
                        message={getFieldError('players', 'remember_music_queue')}
                    />
                    <FormControlLabel
                        control={
                            <Switch
                                checked={values.players.remember_video_progress}
                                onChange={(_, checked) =>
                                    changeField('players', 'remember_video_progress', checked)
                                }
                                disabled={disableActions}
                            />
                        }
                        label={t('SETTINGS_PLAYERS_REMEMBER_VIDEO_PROGRESS')}
                    />
                    <SettingsFieldError
                        message={getFieldError('players', 'remember_video_progress')}
                    />
                    <FormControlLabel
                        control={
                            <Switch
                                checked={values.players.autoplay_next_video}
                                onChange={(_, checked) =>
                                    changeField('players', 'autoplay_next_video', checked)
                                }
                                disabled={disableActions}
                            />
                        }
                        label={t('SETTINGS_PLAYERS_AUTOPLAY_NEXT_VIDEO')}
                    />
                    <SettingsFieldError message={getFieldError('players', 'autoplay_next_video')} />
                    <FormControl fullWidth>
                        <InputLabel id="settings-slideshow-label">
                            {t('SETTINGS_PLAYERS_SLIDESHOW_INTERVAL')}
                        </InputLabel>
                        <Select
                            labelId="settings-slideshow-label"
                            value={String(values.players.image_slideshow_seconds)}
                            label={t('SETTINGS_PLAYERS_SLIDESHOW_INTERVAL')}
                            onChange={(event) =>
                                changeField(
                                    'players',
                                    'image_slideshow_seconds',
                                    Number(event.target.value)
                                )
                            }
                            disabled={disableActions}
                        >
                            {slideshowOptions.map((option) => (
                                <MenuItem key={option.value} value={String(option.value)}>
                                    {option.label}
                                </MenuItem>
                            ))}
                        </Select>
                    </FormControl>
                    <SettingsFieldError
                        message={getFieldError('players', 'image_slideshow_seconds')}
                    />
                </SettingsGroupSection>
            </>
        ),

        appearance: (
            <>
                <SettingsGroupSection
                    title={t('SETTINGS_SECTION_APPEARANCE')}
                    saveStatus={getSaveStatus('appearance')}
                    saveErrorMessage={getGroupError('appearance')}
                    description={t('SETTINGS_SECTION_APPEARANCE_DESCRIPTION')}
                    isUnavailable={isSettingsUnavailable}
                    loadError={loadError}
                    onRetry={retryLoad}
                >
                    <FormControl fullWidth>
                        <InputLabel id="settings-accent-label">
                            {t('SETTINGS_APPEARANCE_ACCENT')}
                        </InputLabel>
                        <Select
                            labelId="settings-accent-label"
                            value={values.appearance.accent_color}
                            label={t('SETTINGS_APPEARANCE_ACCENT')}
                            onChange={(event) =>
                                changeField(
                                    'appearance',
                                    'accent_color',
                                    event.target.value as 'violet' | 'cyan' | 'rose'
                                )
                            }
                            disabled={disableActions}
                        >
                            {accentOptions.map((option) => (
                                <MenuItem key={option.value} value={option.value}>
                                    {option.label}
                                </MenuItem>
                            ))}
                        </Select>
                    </FormControl>
                    <SettingsFieldError message={getFieldError('appearance', 'accent_color')} />
                    <FormControl fullWidth>
                        <InputLabel id="settings-theme-label">
                            {t('SETTINGS_APPEARANCE_THEME')}
                        </InputLabel>
                        <Select
                            labelId="settings-theme-label"
                            value={values.appearance.theme_mode}
                            label={t('SETTINGS_APPEARANCE_THEME')}
                            onChange={(event) =>
                                changeField(
                                    'appearance',
                                    'theme_mode',
                                    event.target.value as 'dark' | 'light' | 'system'
                                )
                            }
                            disabled={disableActions}
                        >
                            {themeModeOptions.map((option) => (
                                <MenuItem key={option.value} value={option.value}>
                                    {option.label}
                                </MenuItem>
                            ))}
                        </Select>
                    </FormControl>
                    <SettingsFieldError message={getFieldError('appearance', 'theme_mode')} />
                    <FormControlLabel
                        control={
                            <Switch
                                checked={values.appearance.reduce_motion}
                                onChange={(_, checked) =>
                                    changeField('appearance', 'reduce_motion', checked)
                                }
                                disabled={disableActions}
                            />
                        }
                        label={t('SETTINGS_APPEARANCE_REDUCE_MOTION')}
                    />
                    <SettingsFieldError message={getFieldError('appearance', 'reduce_motion')} />
                    <div className={styles.swatches}>
                        {accentOptions.map((option) => (
                            <div key={option.value} className={styles.swatchRow}>
                                <span
                                    className={`${styles.swatch} ${styles[`swatch${option.value}`]}`}
                                    aria-hidden="true"
                                />
                                <span>{option.label}</span>
                            </div>
                        ))}
                    </div>
                </SettingsGroupSection>
            </>
        ),

        language: (
            <>
                <SettingsGroupSection
                    title={t('SETTINGS_SECTION_LANGUAGE')}
                    saveStatus={getSaveStatus('language')}
                    saveErrorMessage={getGroupError('language')}
                    description={t('SETTINGS_SECTION_LANGUAGE_DESCRIPTION')}
                    isUnavailable={isSettingsUnavailable}
                    loadError={loadError}
                    onRetry={retryLoad}
                >
                    <FormControl fullWidth>
                        <InputLabel id="settings-language-label">{t('LANGUAGE')}</InputLabel>
                        <Select
                            labelId="settings-language-label"
                            value={values.language.current}
                            label={t('LANGUAGE')}
                            onChange={(event) =>
                                changeField('language', 'current', event.target.value)
                            }
                            disabled={disableActions}
                        >
                            {languageOptions.map((option) => (
                                <MenuItem key={option.value} value={option.value}>
                                    {option.label}
                                </MenuItem>
                            ))}
                        </Select>
                    </FormControl>
                    <SettingsFieldError message={getFieldError('language', 'current')} />
                    <p className={styles.hint}>{t('SETTINGS_LANGUAGE_HELP')}</p>
                </SettingsGroupSection>
            </>
        ),

        'system-monitor': <SystemMonitorSettingsSection className={styles.panel} />,

        trash: <TrashSettingsSection className={styles.panel} />,

        update: <UpdateSettingsSection className={styles.panel} />,
        about: <AboutSettingsSection className={styles.panel} />,
    };

    return (
        <PageContainer>
            <PageHeader
                title={t('SETTINGS_PAGE_TITLE')}
                subtitle={t('SETTINGS_PAGE_DESCRIPTION')}
                actions={
                    isSettingsUnavailable ? null : (
                        <>
                            <Chip
                                label={`${t('SETTINGS_SUMMARY_WORKERS')}: ${settings.indexing.workers_enabled ? t('SETTINGS_STATUS_ENABLED') : t('SETTINGS_STATUS_DISABLED')}`}
                                variant="outlined"
                            />
                            <Chip
                                label={`${t('LANGUAGE')}: ${values.language.current}`}
                                variant="outlined"
                            />
                        </>
                    )
                }
            />

            <div className={styles.layout}>
                <SettingsIndex search={search} />
                <div className={styles.groups}>
                    {settingsGroups.map((group) => (
                        <section
                            key={group.id}
                            className={styles.group}
                            hidden={
                                !getSettingsSectionsOfGroup(group.id).some((section) =>
                                    search.matchingSectionIds.has(section.id)
                                )
                            }
                        >
                            <h2 className={styles.groupTitle}>{t(group.labelKey)}</h2>
                            <div className={styles.grid}>
                                {getSettingsSectionsOfGroup(group.id).map((section) => (
                                    <SettingsSectionAnchor
                                        key={section.id}
                                        sectionId={section.id}
                                        isHidden={!search.matchingSectionIds.has(section.id)}
                                    >
                                        {sectionContents[section.id]}
                                    </SettingsSectionAnchor>
                                ))}
                            </div>
                        </section>
                    ))}
                </div>
            </div>

            <footer className={styles.footer}>
                <div className={styles.links}>
                    <Button component={Link} to={appRoutes.analytics} variant="outlined">
                        {t('ANALYTICS')}
                    </Button>
                    <Button component={Link} to={appRoutes.about} variant="text">
                        {t('ABOUT')}
                    </Button>
                </div>
            </footer>
        </PageContainer>
    );
};

export default SettingsScreen;
