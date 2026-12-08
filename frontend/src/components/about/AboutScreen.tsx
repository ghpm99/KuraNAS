import { Link } from 'react-router-dom';
import { Button, Chip } from '@mui/material';
import { Copy, ExternalLink } from 'lucide-react';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import ExternalDependenciesPanel from '@/components/dependencies/ExternalDependenciesPanel';
import UpdatePanel from '@/components/update/UpdatePanel';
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
        logDir,
        logDirCopied,
        copyLogDir,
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
                        <h2 className={styles.sectionTitle}>{t('ABOUT_SECTION_UPDATE_TITLE')}</h2>
                        <p className={styles.sectionDescription}>
                            {t('ABOUT_SECTION_UPDATE_DESCRIPTION')}
                        </p>
                    </div>

                    <UpdatePanel />
                </section>

                <section className={`${styles.panel} ${styles.dependenciesPanel}`}>
                    <div className={styles.sectionHeader}>
                        <h2 className={styles.sectionTitle}>
                            {t('ABOUT_SECTION_DEPENDENCIES_TITLE')}
                        </h2>
                        <p className={styles.sectionDescription}>
                            {t('ABOUT_SECTION_DEPENDENCIES_DESCRIPTION')}
                        </p>
                    </div>

                    <ExternalDependenciesPanel />
                </section>

                <section className={`${styles.panel} ${styles.toolsPanel}`}>
                    <div className={styles.sectionHeader}>
                        <h2 className={styles.sectionTitle}>{t('ABOUT_SECTION_TOOLS_TITLE')}</h2>
                        <p className={styles.sectionDescription}>
                            {t('ABOUT_SECTION_TOOLS_DESCRIPTION')}
                        </p>
                    </div>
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
                        <article className={styles.toolCard}>
                            <div>
                                <h3 className={styles.toolTitle}>{t('ABOUT_LOGS_TITLE')}</h3>
                                <p className={styles.toolDescription}>
                                    {logDir
                                        ? t('ABOUT_LOGS_DESCRIPTION')
                                        : t('ABOUT_LOGS_UNAVAILABLE')}
                                </p>
                                {logDir ? <code className={styles.logPath}>{logDir}</code> : null}
                            </div>
                            {logDir ? (
                                <Button
                                    variant="outlined"
                                    onClick={() => void copyLogDir()}
                                    startIcon={<Copy size={14} />}
                                >
                                    {logDirCopied
                                        ? t('ABOUT_LOGS_PATH_COPIED')
                                        : t('ABOUT_COPY_LOGS_PATH')}
                                </Button>
                            ) : null}
                        </article>
                    </div>
                </section>
            </div>
        </PageContainer>
    );
};

export default AboutScreen;
