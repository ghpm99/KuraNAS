import { Link } from 'react-router-dom';
import { Alert, Button, Chip, CircularProgress } from '@mui/material';
import { Copy, Download, ExternalLink, Wand2 } from 'lucide-react';
import { appRoutes } from '@/app/routes';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import styles from './AboutScreen.module.css';
import { useAboutScreen } from './useAboutScreen';

const AboutScreen = () => {
    const {
        t,
        version,
        workersEnabled,
        runtimeDetails,
        buildDetails,
        tools,
        copied,
        copyCommitHash,
        updateStatus,
        updateDetails,
        isCheckingUpdate,
        isUpdateError,
        isApplyingUpdate,
        triggerUpdate,
        restartNotice,
    } = useAboutScreen();

    return (
        <PageContainer>
            <PageHeader
                title={t('ABOUT_PAGE_TITLE')}
                subtitle={t('ABOUT_PAGE_DESCRIPTION')}
                actions={
                    <>
                        <Chip
                            label={`${t('ABOUT_RUNTIME_VERSION')}: ${version}`}
                            color="primary"
                            variant="outlined"
                        />
                        <Chip
                            label={workersEnabled ? t('ABOUT_WORKERS_ON') : t('ABOUT_WORKERS_OFF')}
                            color={workersEnabled ? 'success' : 'default'}
                            variant="outlined"
                        />
                    </>
                }
            />

            <div className={styles.grid}>
                <section className={styles.panel}>
                    <div className={styles.sectionHeader}>
                        <h2 className={styles.sectionTitle}>{t('ABOUT_SECTION_RUNTIME_TITLE')}</h2>
                        <p className={styles.sectionDescription}>
                            {t('ABOUT_SECTION_RUNTIME_DESCRIPTION')}
                        </p>
                    </div>
                    <dl className={styles.detailList}>
                        {runtimeDetails.map((item) => (
                            <div key={item.label} className={styles.detailRow}>
                                <dt className={styles.detailLabel}>{item.label}</dt>
                                <dd className={styles.detailValue}>{item.value}</dd>
                            </div>
                        ))}
                    </dl>
                </section>

                <section className={styles.panel}>
                    <div className={styles.sectionHeader}>
                        <h2 className={styles.sectionTitle}>{t('ABOUT_SECTION_BUILD_TITLE')}</h2>
                        <p className={styles.sectionDescription}>
                            {t('ABOUT_SECTION_BUILD_DESCRIPTION')}
                        </p>
                    </div>
                    <dl className={styles.detailList}>
                        {buildDetails.map((item, index) => (
                            <div key={item.label} className={styles.detailRow}>
                                <dt className={styles.detailLabel}>{item.label}</dt>
                                <dd
                                    className={
                                        index === 0
                                            ? `${styles.detailValue} ${styles.commitValue}`
                                            : styles.detailValue
                                    }
                                >
                                    {index === 0 ? (
                                        <div className={styles.commitRow}>
                                            <span>{item.value}</span>
                                            <Button
                                                variant="text"
                                                size="small"
                                                onClick={() => void copyCommitHash()}
                                                startIcon={<Copy size={14} />}
                                            >
                                                {copied
                                                    ? t('ABOUT_COMMIT_COPIED')
                                                    : t('ABOUT_COPY_COMMIT')}
                                            </Button>
                                        </div>
                                    ) : (
                                        item.value
                                    )}
                                </dd>
                            </div>
                        ))}
                    </dl>
                </section>

                <section className={`${styles.panel} ${styles.updatePanel}`}>
                    <div className={styles.sectionHeader}>
                        <div className={styles.updateHeaderRow}>
                            <div>
                                <h2 className={styles.sectionTitle}>
                                    {t('ABOUT_SECTION_UPDATE_TITLE')}
                                </h2>
                                <p className={styles.sectionDescription}>
                                    {t('ABOUT_SECTION_UPDATE_DESCRIPTION')}
                                </p>
                            </div>
                            {!isCheckingUpdate && !isUpdateError && updateStatus && (
                                <Chip
                                    label={
                                        updateStatus.update_available
                                            ? t('ABOUT_UPDATE_AVAILABLE')
                                            : t('ABOUT_UPDATE_UP_TO_DATE')
                                    }
                                    color={updateStatus.update_available ? 'warning' : 'success'}
                                    variant="outlined"
                                />
                            )}
                        </div>
                    </div>

                    {isCheckingUpdate && (
                        <div className={styles.updateLoading}>
                            <CircularProgress size={24} />
                        </div>
                    )}

                    {isUpdateError && (
                        <p className={styles.updateError}>{t('ABOUT_UPDATE_CHECK_ERROR')}</p>
                    )}

                    {!isCheckingUpdate && !isUpdateError && updateStatus && (
                        <>
                            <dl className={styles.detailList}>
                                {updateDetails.map((item) => (
                                    <div key={item.label} className={styles.detailRow}>
                                        <dt className={styles.detailLabel}>{item.label}</dt>
                                        <dd className={styles.detailValue}>{item.value}</dd>
                                    </div>
                                ))}
                            </dl>

                            {updateStatus.release_notes && (
                                <div className={styles.releaseNotes}>
                                    <h3 className={styles.detailLabel}>
                                        {t('ABOUT_UPDATE_RELEASE_NOTES')}
                                    </h3>
                                    <p className={styles.detailValue}>
                                        {updateStatus.release_notes}
                                    </p>
                                </div>
                            )}

                            {updateStatus.update_available && (
                                <div className={styles.updateActions}>
                                    <Button
                                        variant="contained"
                                        color="primary"
                                        startIcon={
                                            isApplyingUpdate ? (
                                                <CircularProgress size={16} color="inherit" />
                                            ) : (
                                                <Download size={16} />
                                            )
                                        }
                                        disabled={isApplyingUpdate}
                                        onClick={() => triggerUpdate()}
                                    >
                                        {isApplyingUpdate
                                            ? t('ABOUT_UPDATE_APPLYING')
                                            : t('ABOUT_UPDATE_APPLY')}
                                    </Button>
                                </div>
                            )}

                            {restartNotice && (
                                <Alert severity="info" data-testid="update-restart-notice">
                                    {restartNotice}
                                </Alert>
                            )}
                        </>
                    )}
                </section>

                <section className={`${styles.panel} ${styles.toolsPanel}`}>
                    <div className={styles.sectionHeader}>
                        <h2 className={styles.sectionTitle}>{t('ABOUT_SECTION_TOOLS_TITLE')}</h2>
                        <p className={styles.sectionDescription}>
                            {t('ABOUT_SECTION_TOOLS_DESCRIPTION')}
                        </p>
                    </div>
                    <article className={styles.toolCard}>
                        <div>
                            <h3 className={styles.toolTitle}>{t('ENV_WIZARD_TITLE')}</h3>
                            <p className={styles.toolDescription}>{t('ENV_WIZARD_DESCRIPTION')}</p>
                        </div>
                        <Button
                            component={Link}
                            to={appRoutes.configWizard}
                            variant="contained"
                            startIcon={<Wand2 size={14} />}
                        >
                            {t('ENV_WIZARD_OPEN')}
                        </Button>
                    </article>
                    <div className={styles.toolsGrid}>
                        {tools.map((tool) => (
                            <article key={tool.href} className={styles.toolCard}>
                                <div>
                                    <h3 className={styles.toolTitle}>{tool.title}</h3>
                                    <p className={styles.toolDescription}>{tool.description}</p>
                                </div>
                                <Button
                                    component={Link}
                                    to={tool.href}
                                    variant="outlined"
                                    endIcon={<ExternalLink size={14} />}
                                >
                                    {t('ABOUT_OPEN_TOOL')}
                                </Button>
                            </article>
                        ))}
                    </div>
                </section>
            </div>
        </PageContainer>
    );
};

export default AboutScreen;
