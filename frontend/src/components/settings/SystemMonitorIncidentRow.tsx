import { Chip } from '@mui/material';
import { useId, useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import type { SystemMonitorIncident } from '@/types/systemMonitor';
import SystemMonitorIncidentDetails from './SystemMonitorIncidentDetails';
import { formatIncidentInstant } from './systemMonitorInstant';
import styles from './SystemMonitorSettingsSection.module.css';

const severityColors = { info: 'default', warning: 'warning', critical: 'error' } as const;

const SystemMonitorIncidentRow = ({ incident }: { incident: SystemMonitorIncident }) => {
    const { t } = useI18n();
    const languageTag = useAppLanguageTag();
    const detailsId = useId();
    const [isExpanded, setIsExpanded] = useState(false);

    const facts = [
        formatIncidentInstant(incident.started_at, languageTag),
        incident.duration_label,
        incident.kind_label,
        incident.component,
        incident.occurrence_count > 1
            ? t('SYSTEM_MONITOR_INCIDENT_OCCURRENCES', { count: String(incident.occurrence_count) })
            : '',
    ].filter(Boolean);

    return (
        <li className={styles.incident}>
            <button
                type="button"
                className={styles.incidentButton}
                aria-expanded={isExpanded}
                aria-controls={detailsId}
                onClick={() => setIsExpanded((wasExpanded) => !wasExpanded)}
            >
                <span className={styles.incidentTitle}>{incident.title}</span>
                <span className={styles.muted}>{facts.join(' · ')}</span>
                <span className={styles.chips}>
                    <Chip
                        size="small"
                        color={severityColors[incident.severity]}
                        label={incident.severity_label}
                    />
                    {incident.ended_at === null ? (
                        <Chip
                            size="small"
                            color="error"
                            variant="outlined"
                            label={t('SYSTEM_MONITOR_INCIDENT_ONGOING')}
                        />
                    ) : null}
                </span>
            </button>
            <div id={detailsId}>
                {isExpanded ? <SystemMonitorIncidentDetails incident={incident} /> : null}
            </div>
        </li>
    );
};

export default SystemMonitorIncidentRow;
