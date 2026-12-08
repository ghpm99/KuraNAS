import { Button, Chip } from '@mui/material';
import { Check, Copy, Download } from 'lucide-react';
import { useState } from 'react';
import type { DownloadItem } from '@/types/downloads';
import { getInstallStepKeys, getPlatformLabelKey } from './downloadInstallInstructions';
import styles from './DownloadsScreen.module.css';

const CHECKSUM_VISIBLE_LENGTH = 12;

type DownloadCardProps = {
    item: DownloadItem;
    t: (key: string, params?: Record<string, string>) => string;
    formatSize: (sizeBytes: number) => string;
    downloadHref: string;
    isChecksumCopied: boolean;
    onCopyChecksum: () => void;
    isRecommendedForDevice?: boolean;
};

const truncateChecksum = (checksum: string): string =>
    checksum.length > CHECKSUM_VISIBLE_LENGTH
        ? `${checksum.slice(0, CHECKSUM_VISIBLE_LENGTH)}…`
        : checksum;

const DownloadCard = ({
    item,
    t,
    formatSize,
    downloadHref,
    isChecksumCopied,
    onCopyChecksum,
    isRecommendedForDevice = false,
}: DownloadCardProps) => {
    const [isInstructionsOpen, setIsInstructionsOpen] = useState(false);
    const installStepKeys = getInstallStepKeys(item);
    const platformLabelKey = getPlatformLabelKey(item.platform);
    const platformLabel = platformLabelKey ? t(platformLabelKey) : item.platform;
    const instructionsId = `download-instructions-${item.id}`;
    const hasKnownSize = Number.isFinite(item.size_bytes);

    return (
        <article
            className={isRecommendedForDevice ? `${styles.card} ${styles.recommendedCard}` : styles.card}
        >
            <div className={styles.cardHeader}>
                <h2 className={styles.cardTitle}>{item.name}</h2>
                {isRecommendedForDevice && (
                    <Chip size="small" color="primary" label={t('DOWNLOADS_RECOMMENDED_FOR_DEVICE')} />
                )}
                {item.description && <p className={styles.cardDescription}>{item.description}</p>}
            </div>

            <div className={styles.meta}>
                {platformLabel && (
                    <Chip
                        size="small"
                        variant="outlined"
                        label={`${t('DOWNLOADS_PLATFORM')}: ${platformLabel}`}
                    />
                )}
                {item.version && (
                    <Chip
                        size="small"
                        variant="outlined"
                        label={`${t('DOWNLOADS_VERSION')}: ${item.version}`}
                    />
                )}
                {item.min_os && (
                    <Chip
                        size="small"
                        variant="outlined"
                        label={`${t('DOWNLOADS_MIN_OS')}: ${item.min_os}`}
                    />
                )}
                {hasKnownSize && (
                    <Chip
                        size="small"
                        variant="outlined"
                        label={`${t('DOWNLOADS_SIZE')}: ${formatSize(item.size_bytes)}`}
                    />
                )}
            </div>

            {item.sha256 && (
                <div className={styles.checksum}>
                    <span>{t('DOWNLOADS_CHECKSUM')}:</span>
                    <code title={item.sha256}>{truncateChecksum(item.sha256)}</code>
                    <Button
                        size="small"
                        variant="text"
                        onClick={onCopyChecksum}
                        startIcon={isChecksumCopied ? <Check size={14} /> : <Copy size={14} />}
                    >
                        {isChecksumCopied
                            ? t('DOWNLOADS_CHECKSUM_COPIED')
                            : t('DOWNLOADS_CHECKSUM_COPY')}
                    </Button>
                </div>
            )}

            {installStepKeys.length > 0 && (
                <div>
                    <Button
                        size="small"
                        variant="text"
                        aria-expanded={isInstructionsOpen}
                        aria-controls={instructionsId}
                        onClick={() => setIsInstructionsOpen((isOpen) => !isOpen)}
                    >
                        {t('DOWNLOADS_HOW_TO_INSTALL')}
                    </Button>
                    {isInstructionsOpen && (
                        <ol id={instructionsId} className={styles.steps}>
                            {installStepKeys.map((stepKey) => (
                                <li key={stepKey}>{t(stepKey)}</li>
                            ))}
                        </ol>
                    )}
                </div>
            )}

            <div className={styles.actions}>
                <Button
                    component="a"
                    href={downloadHref}
                    download
                    variant="contained"
                    startIcon={<Download size={16} />}
                >
                    {t('DOWNLOADS_BUTTON')}
                </Button>
            </div>
        </article>
    );
};

export default DownloadCard;
