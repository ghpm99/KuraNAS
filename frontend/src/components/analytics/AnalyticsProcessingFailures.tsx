import { useEffect, useRef, useState } from 'react';
import { Link as RouterLink, useLocation, useSearchParams } from 'react-router-dom';
import {
    Button,
    FormControl,
    InputLabel,
    Link,
    MenuItem,
    Select,
    Skeleton,
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableRow,
} from '@mui/material';
import { buildFilesUrl } from '@/app/routes';
import EmptyState from '@/components/emptyState/emptyState';
import useI18n from '@/components/i18n/provider/i18nContext';
import ConfirmDialog from '@/components/confirmDialog/ConfirmDialog';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import AnalyticsSection from '@/components/analytics/AnalyticsSection';
import {
    parseProcessingStage,
    processingStageLabelKeys,
    processingStageQueryParam,
} from '@/components/analytics/processingStageFilter';
import { processingFailuresSectionId } from '@/components/analytics/processingFailuresSectionId';
import { useRetryFailedProcessing } from '@/components/analytics/useRetryFailedProcessing';
import { useProcessingFailuresPage } from '@/components/analytics/useProcessingFailuresPage';
import { useFormatRelativeDate } from '@/shared/hooks/useFormatRelativeDate';
import { processingStages, type ProcessingStage } from '@/types/analytics';
import styles from './AnalyticsProcessingFailures.module.css';

const allStagesValue = 'all';

const AnalyticsProcessingFailures = () => {
    const { t } = useI18n();
    const formatRelativeDate = useFormatRelativeDate();
    const [searchParams, setSearchParams] = useSearchParams();
    const { hash } = useLocation();
    const sectionRef = useRef<HTMLElement>(null);

    useEffect(() => {
        if (hash === `#${processingFailuresSectionId}`) {
            sectionRef.current?.scrollIntoView?.({ behavior: 'smooth', block: 'start' });
        }
    }, [hash]);
    const stage = parseProcessingStage(searchParams.toString());
    const {
        failures,
        isPending,
        isError,
        isFetchNextPageError,
        isFetchingNextPage,
        hasNextPage,
        fetchNextPage,
        errorMessage,
        retry,
    } = useProcessingFailuresPage(stage);

    const { retryFailures, isRetrying } = useRetryFailedProcessing();
    const [isConfirmingRetry, setIsConfirmingRetry] = useState(false);

    const confirmRetry = () => {
        setIsConfirmingRetry(false);
        retryFailures(stage);
    };

    const retryConfirmationMessage = stage
        ? t('ANALYTICS_FAILURES_RETRY_CONFIRM_STAGE', { stage: t(processingStageLabelKeys[stage]) })
        : t('ANALYTICS_FAILURES_RETRY_CONFIRM_ALL');

    const changeStage = (nextStage: ProcessingStage | undefined) => {
        const nextSearchParams = new URLSearchParams(searchParams);
        if (nextStage) {
            nextSearchParams.set(processingStageQueryParam, nextStage);
        } else {
            nextSearchParams.delete(processingStageQueryParam);
        }
        setSearchParams(nextSearchParams);
    };

    const isListFullyLoaded = failures.length > 0 && !hasNextPage && !isFetchNextPageError;

    const emptyState = stage ? (
        <EmptyState
            title={t('ANALYTICS_FAILURES_EMPTY_FILTERED')}
            actions={
                <Button size="small" onClick={() => changeStage(undefined)}>
                    {t('ANALYTICS_FAILURES_CLEAR_FILTER')}
                </Button>
            }
        />
    ) : (
        <EmptyState title={t('ANALYTICS_FAILURES_EMPTY')} />
    );

    const renderList = () => {
        if (isPending) {
            return <Skeleton variant="rounded" height={72} role="status" />;
        }
        return (
            <ListFeedback
                isEmpty={failures.length === 0}
                isError={isError}
                isNextPageError={isFetchNextPageError}
                errorTitle={t('ANALYTICS_FAILURES_ERROR_TITLE')}
                errorMessage={errorMessage}
                onRetry={retry}
                hasNextPage={hasNextPage}
                isFetchingNextPage={isFetchingNextPage}
                onLoadMore={fetchNextPage}
                emptyState={emptyState}
            >
                <Table size="small">
                    <TableHead>
                        <TableRow>
                            <TableCell>{t('NAME')}</TableCell>
                            <TableCell>{t('ANALYTICS_FAILURES_COLUMN_STAGE')}</TableCell>
                            <TableCell>{t('ANALYTICS_FAILURES_COLUMN_REASON')}</TableCell>
                            <TableCell align="right">
                                {t('ANALYTICS_FAILURES_COLUMN_WHEN')}
                            </TableCell>
                        </TableRow>
                    </TableHead>
                    <TableBody>
                        {failures.map((failure) => (
                            <TableRow key={`${failure.file_id}:${failure.stage}`} hover>
                                <TableCell>
                                    {failure.path ? (
                                        <Link
                                            component={RouterLink}
                                            to={buildFilesUrl(failure.path)}
                                        >
                                            {failure.name}
                                        </Link>
                                    ) : (
                                        failure.name
                                    )}
                                </TableCell>
                                <TableCell>{t(processingStageLabelKeys[failure.stage])}</TableCell>
                                <TableCell className={styles.errorText}>{failure.error}</TableCell>
                                <TableCell align="right">
                                    {formatRelativeDate(failure.failed_at)}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
                {isListFullyLoaded ? (
                    <p className={styles.listEndTotal}>
                        {t('ANALYTICS_FAILURES_TOTAL', { count: String(failures.length) })}
                    </p>
                ) : null}
            </ListFeedback>
        );
    };

    return (
        <section id={processingFailuresSectionId} ref={sectionRef}>
            <AnalyticsSection title={t('ANALYTICS_FAILURES_TITLE')} loading={false}>
                <div className={styles.toolbar}>
                    <FormControl size="small" sx={{ minWidth: 200 }}>
                        <InputLabel id="analytics-failures-stage">
                            {t('ANALYTICS_FAILURES_COLUMN_STAGE')}
                        </InputLabel>
                        <Select
                            labelId="analytics-failures-stage"
                            label={t('ANALYTICS_FAILURES_COLUMN_STAGE')}
                            value={stage ?? allStagesValue}
                            onChange={(event) =>
                                changeStage(
                                    processingStages.find((option) => option === event.target.value)
                                )
                            }
                        >
                            <MenuItem value={allStagesValue}>
                                {t('ANALYTICS_FAILURES_STAGE_ALL')}
                            </MenuItem>
                            {processingStages.map((option) => (
                                <MenuItem key={option} value={option}>
                                    {t(processingStageLabelKeys[option])}
                                </MenuItem>
                            ))}
                        </Select>
                    </FormControl>
                    <Button
                        variant="outlined"
                        disabled={failures.length === 0 || isRetrying}
                        onClick={() => setIsConfirmingRetry(true)}
                    >
                        {t('ANALYTICS_FAILURES_RETRY_ACTION')}
                    </Button>
                </div>
                <ConfirmDialog
                    isOpen={isConfirmingRetry}
                    title={t('ANALYTICS_FAILURES_RETRY_ACTION')}
                    message={retryConfirmationMessage}
                    confirmLabel={t('ANALYTICS_FAILURES_RETRY_ACTION')}
                    isDestructive={false}
                    onCancel={() => setIsConfirmingRetry(false)}
                    onConfirm={confirmRetry}
                />
                {renderList()}
            </AnalyticsSection>
        </section>
    );
};

export default AnalyticsProcessingFailures;
