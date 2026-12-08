import {
    Alert,
    Button,
    Checkbox,
    Chip,
    IconButton,
    Tooltip,
    CircularProgress,
    FormControlLabel,
    Step,
    StepLabel,
    Stepper,
    Switch,
    TextField,
} from '@mui/material';
import { Copy } from 'lucide-react';
import { useSnackbar } from 'notistack';
import { Link } from 'react-router-dom';
import PageHeader from '@/components/layout/PageHeader';
import { appRoutes } from '@/app/routes';
import { EnvField } from '@/service/configuration';
import useConfigWizard, { generateTokenKey } from './useConfigWizard';
import styles from './ConfigWizardScreen.module.css';

const PATH_TEST_KEYS = ['ENTRY_POINT', 'YTDLP_PATH'];

const ConfigWizardScreen = () => {
    const {
        t,
        isLoading,
        isError,
        loadFailureKind,
        loadFailureMessage,
        reload,
        restartRequired,
        steps,
        activeStep,
        fieldsByGroup,
        fieldValue,
        setField,
        confirmed,
        setConfirmed,
        changedDangerous,
        pendingChanges,
        describeChange,
        savedResult,
        isLastStep,
        goNext,
        goBack,
        isCurrentStepValid,
        fieldErrorMessage,
        shouldWarnAboutFailedDbTest,
        dbTestResult,
        pathTestResults,
        runDbTest,
        runPathTest,
        save,
        isSaving,
    } = useConfigWizard();

    const { enqueueSnackbar } = useSnackbar();

    const copyBackupPath = async (backupPath: string) => {
        try {
            await navigator.clipboard.writeText(backupPath);
            enqueueSnackbar(t('ENV_BACKUP_PATH_COPIED'), { variant: 'success' });
        } catch {
            enqueueSnackbar(t('ENV_BACKUP_PATH_COPY_FAILED'), { variant: 'error' });
        }
    };

    const renderField = (field: EnvField) => {
        const label = t(`ENV_FIELD_${field.key}`);
        const value = fieldValue(field);
        const errorMessage = fieldErrorMessage(field);
        const pathTestResult = pathTestResults[field.key];

        if (field.kind === 'bool') {
            return (
                <FormControlLabel
                    key={field.key}
                    control={
                        <Switch
                            checked={value === 'true'}
                            onChange={(_, checked) =>
                                setField(field.key, checked ? 'true' : 'false')
                            }
                        />
                    }
                    label={label}
                />
            );
        }

        if (field.kind === 'secret') {
            return (
                <div key={field.key} className={styles.field}>
                    <TextField
                        fullWidth
                        type="password"
                        label={label}
                        value={value}
                        placeholder={t('ENV_SECRET_PLACEHOLDER')}
                        error={errorMessage !== undefined}
                        helperText={errorMessage}
                        onChange={(event) => setField(field.key, event.target.value)}
                    />
                    <div className={styles.fieldMeta}>
                        <Chip
                            size="small"
                            label={
                                field.configured
                                    ? t('ENV_SECRET_CONFIGURED')
                                    : t('ENV_SECRET_EMPTY')
                            }
                            color={field.configured ? 'success' : 'default'}
                            variant="outlined"
                        />
                        {field.key === 'EMAIL_TOKEN_KEY' ? (
                            <Button
                                size="small"
                                onClick={() => setField(field.key, generateTokenKey())}
                            >
                                {t('ENV_GENERATE_TOKEN_KEY')}
                            </Button>
                        ) : null}
                    </div>
                    {field.key === 'EMAIL_TOKEN_KEY' ? (
                        <Alert severity="warning">{t('ENV_TOKEN_KEY_WARNING')}</Alert>
                    ) : null}
                </div>
            );
        }

        return (
            <div key={field.key} className={styles.field}>
                <TextField
                    fullWidth
                    type={field.kind === 'int' ? 'number' : 'text'}
                    label={label}
                    value={value}
                    error={errorMessage !== undefined}
                    helperText={errorMessage}
                    onChange={(event) => setField(field.key, event.target.value)}
                />
                {PATH_TEST_KEYS.includes(field.key) && value.trim() !== '' ? (
                    <Button size="small" onClick={() => void runPathTest(field.key)}>
                        {t('ENV_TEST_PATH_BUTTON')}
                    </Button>
                ) : null}
                {pathTestResult ? (
                    <Alert severity={pathTestResult.ok ? 'success' : 'error'}>
                        {pathTestResult.message}
                    </Alert>
                ) : null}
            </div>
        );
    };

    const renderSavedResult = (backupPath: string | undefined) => (
        <Alert severity="success" className={styles.savedResult}>
            <strong>{t('ENV_SAVED_TITLE')}</strong>
            {backupPath ? (
                <>
                    <p className={styles.hint}>{t('ENV_SAVED_BACKUP_PATH')}</p>
                    <div className={styles.backupPathRow}>
                        <code className={styles.backupPath}>{backupPath}</code>
                        <Tooltip title={t('ENV_BACKUP_PATH_COPY')}>
                            <IconButton
                                size="small"
                                aria-label={t('ENV_BACKUP_PATH_COPY')}
                                onClick={() => void copyBackupPath(backupPath)}
                            >
                                <Copy size={14} />
                            </IconButton>
                        </Tooltip>
                    </div>
                </>
            ) : (
                <p className={styles.hint}>{t('ENV_SAVED_NO_BACKUP')}</p>
            )}
            <strong>{t('ENV_RESTART_HOW_TITLE')}</strong>
            <p className={styles.hint}>{t('ENV_RESTART_HOW_WINDOWS')}</p>
            <p className={styles.hint}>{t('ENV_RESTART_HOW_LINUX')}</p>
        </Alert>
    );

    const renderReview = () => {
        if (savedResult && pendingChanges.length === 0) {
            return renderSavedResult(savedResult.backupPath);
        }

        if (pendingChanges.length === 0) {
            return <p className={styles.hint}>{t('ENV_REVIEW_NO_CHANGES')}</p>;
        }

        return (
            <ul className={styles.reviewList}>
                {pendingChanges.map((key) => (
                    <li key={key} className={styles.reviewItem}>
                        {describeChange(key)}
                    </li>
                ))}
            </ul>
        );
    };

    if (isLoading) {
        return (
            <div className={styles.center}>
                <CircularProgress />
            </div>
        );
    }

    if (isError) {
        const isLoopbackOnly = loadFailureKind === 'loopbackOnly';
        const alertMessage =
            loadFailureKind === 'serverUnreachable'
                ? t('ENV_WIZARD_SERVER_UNREACHABLE')
                : (loadFailureMessage ?? t('ENV_WIZARD_LOAD_ERROR'));
        return (
            <div className={styles.page}>
                <Alert severity="warning">{alertMessage}</Alert>
                {isLoopbackOnly ? (
                    <p className={styles.hint}>{t('ENV_WIZARD_LOOPBACK_HELP')}</p>
                ) : (
                    <Button variant="outlined" onClick={reload}>
                        {t('ENV_WIZARD_RETRY')}
                    </Button>
                )}
                <Button component={Link} to={appRoutes.settings} variant="text">
                    {t('SETTINGS')}
                </Button>
            </div>
        );
    }

    const currentStep = steps[activeStep];
    if (!currentStep) {
        return null;
    }
    const isReview = currentStep.group === 'review';

    return (
        <div className={styles.page}>
            <PageHeader title={t('ENV_WIZARD_TITLE')} subtitle={t('ENV_WIZARD_DESCRIPTION')} />

            {restartRequired ? <Alert severity="info">{t('ENV_RESTART_REQUIRED')}</Alert> : null}

            <Stepper activeStep={activeStep} alternativeLabel className={styles.stepper}>
                {steps.map((step) => (
                    <Step key={step.group}>
                        <StepLabel>{step.title}</StepLabel>
                    </Step>
                ))}
            </Stepper>

            <section className={styles.stepContent}>
                {isReview ? (
                    <>
                        <p className={styles.description}>{t('ENV_REVIEW_DESCRIPTION')}</p>
                        {renderReview()}
                    </>
                ) : (
                    <>
                        <p className={styles.hint}>{t('ENV_TAKES_EFFECT_AFTER_RESTART')}</p>
                        {(fieldsByGroup[currentStep.group] ?? []).map(renderField)}
                    </>
                )}

                {currentStep.group === 'database' ? (
                    <div className={styles.testRow}>
                        <Button variant="outlined" onClick={() => void runDbTest()}>
                            {t('ENV_TEST_DB_BUTTON')}
                        </Button>
                        {dbTestResult ? (
                            <Alert severity={dbTestResult.ok ? 'success' : 'error'}>
                                {dbTestResult.message}
                            </Alert>
                        ) : null}
                    </div>
                ) : null}

                {shouldWarnAboutFailedDbTest ? (
                    <Alert severity="warning">{t('ENV_DB_TEST_FAILED_WARNING')}</Alert>
                ) : null}

                {changedDangerous ? (
                    <FormControlLabel
                        control={
                            <Checkbox
                                checked={confirmed}
                                onChange={(_, checked) => setConfirmed(checked)}
                            />
                        }
                        label={t('ENV_CONFIRM_DANGEROUS')}
                    />
                ) : null}
            </section>

            <footer className={styles.footer}>
                <Button variant="text" disabled={activeStep === 0} onClick={goBack}>
                    {t('ENV_BACK')}
                </Button>
                {isLastStep ? (
                    <Button
                        variant="contained"
                        onClick={save}
                        disabled={
                            isSaving ||
                            pendingChanges.length === 0 ||
                            (changedDangerous && !confirmed)
                        }
                    >
                        {isSaving ? t('SAVING') : t('ENV_SAVE')}
                    </Button>
                ) : (
                    <Button variant="contained" onClick={goNext} disabled={!isCurrentStepValid}>
                        {t('ENV_NEXT')}
                    </Button>
                )}
            </footer>
        </div>
    );
};

export default ConfigWizardScreen;
