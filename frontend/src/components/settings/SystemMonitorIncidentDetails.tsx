import { Button, CircularProgress } from '@mui/material';
import { useQuery } from '@tanstack/react-query';
import { Copy } from 'lucide-react';
import { useSnackbar } from 'notistack';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { listSystemMonitorEvidence } from '@/service/systemMonitor';
import type { SystemMonitorEvidence, SystemMonitorIncident } from '@/types/systemMonitor';
import SettingsSectionLoadError from './SettingsSectionLoadError';
import { formatIncidentInstant } from './systemMonitorInstant';
import styles from './SystemMonitorSettingsSection.module.css';

const hasOriginalText = (evidence: SystemMonitorEvidence) =>
    evidence.raw_text !== '' && evidence.raw_text !== evidence.description;

const incidentReport = (
    incident: SystemMonitorIncident,
    evidenceList: SystemMonitorEvidence[]
): string =>
    [
        `${incident.kind_label} (${incident.severity_label}): ${incident.title}`,
        `${incident.started_at} → ${incident.ended_at ?? '…'}`,
        ...evidenceList.map((evidence) =>
            [
                `${evidence.observed_at} [${evidence.source}] ${evidence.description}`,
                hasOriginalText(evidence) ? evidence.raw_text : '',
            ]
                .filter(Boolean)
                .join('\n')
        ),
    ].join('\n');

const SystemMonitorIncidentDetails = ({ incident }: { incident: SystemMonitorIncident }) => {
    const { t } = useI18n();
    const { enqueueSnackbar } = useSnackbar();
    const languageTag = useAppLanguageTag();
    const evidenceQuery = useQuery({
        queryKey: ['system-monitor', 'evidence', incident.id],
        queryFn: () => listSystemMonitorEvidence(incident.id),
        retry: false,
    });

    if (evidenceQuery.isPending) return <CircularProgress size={16} />;
    if (!Array.isArray(evidenceQuery.data)) {
        return (
            <SettingsSectionLoadError
                error={evidenceQuery.error}
                fallbackMessageKey="SYSTEM_MONITOR_EVIDENCE_LOAD_ERROR"
                onRetry={() => void evidenceQuery.refetch()}
            />
        );
    }
    const evidenceList = evidenceQuery.data;

    const copyDetails = async () => {
        try {
            await navigator.clipboard.writeText(incidentReport(incident, evidenceList));
            enqueueSnackbar(t('SYSTEM_MONITOR_COPY_SUCCESS'), { variant: 'success' });
        } catch {
            enqueueSnackbar(t('SYSTEM_MONITOR_COPY_ERROR'), { variant: 'error' });
        }
    };

    return (
        <div className={styles.details}>
            {evidenceList.length === 0 ? (
                <p className={styles.muted}>{t('SYSTEM_MONITOR_INCIDENT_NO_EVIDENCE')}</p>
            ) : (
                <ol className={styles.evidence}>
                    {evidenceList.map((evidence) => (
                        <li
                            key={`${evidence.observed_at}-${evidence.source}-${evidence.description}`}
                        >
                            <span className={styles.muted}>
                                {formatIncidentInstant(evidence.observed_at, languageTag)} ·{' '}
                                {evidence.source}
                            </span>
                            <p className={styles.text}>{evidence.description}</p>
                            {hasOriginalText(evidence) ? (
                                <pre className={styles.original}>{evidence.raw_text}</pre>
                            ) : null}
                        </li>
                    ))}
                </ol>
            )}
            <Button size="small" startIcon={<Copy size={14} />} onClick={() => void copyDetails()}>
                {t('SYSTEM_MONITOR_COPY_DETAILS')}
            </Button>
        </div>
    );
};

export default SystemMonitorIncidentDetails;
