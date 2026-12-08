import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAbout } from '@/components/providers/aboutProvider/AboutContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

type AboutDetail = {
    label: string;
    value: string;
};

type AboutTool = {
    title: string;
    description: string;
    href: string;
};

const COPY_FEEDBACK_TIMEOUT_MS = 2000;

const formatLocalizedTimestamp = (timestamp: string | undefined, languageTag: string) => {
    if (!timestamp) {
        return '-';
    }

    return formatDateTime(timestamp, languageTag) || timestamp;
};

export const useAboutScreen = () => {
    const about = useAbout();
    const { t } = useI18n();
    const appLanguageTag = useAppLanguageTag();
    const [copied, setCopied] = useState(false);
    const copyFeedbackTimeoutRef = useRef<number | null>(null);
    const [logDirCopied, setLogDirCopied] = useState(false);
    const logDirCopyTimeoutRef = useRef<number | null>(null);

    useEffect(() => {
        const copyFeedbackTimeoutRefs = [copyFeedbackTimeoutRef, logDirCopyTimeoutRef];
        return () => {
            copyFeedbackTimeoutRefs.forEach((timeoutRef) => {
                if (timeoutRef.current !== null) {
                    window.clearTimeout(timeoutRef.current);
                }
            });
        };
    }, []);

    const serverLanguageLabel = useMemo(() => {
        if (!about.server_language) {
            return '-';
        }
        const languageOptionKey = `SETTINGS_LANGUAGE_OPTION_${about.server_language}`;
        const translatedLanguage = t(languageOptionKey);
        return translatedLanguage === languageOptionKey
            ? about.server_language
            : translatedLanguage;
    }, [about.server_language, t]);

    const startedAt = formatLocalizedTimestamp(
        about.startup_time || about.statup_time,
        appLanguageTag
    );

    const runtimeDetails = useMemo<AboutDetail[]>(
        () => [
            { label: t('ABOUT_RUNTIME_VERSION'), value: about.version || '-' },
            { label: t('ABOUT_RUNTIME_ROOT'), value: about.path || '-' },
            {
                label: t('ABOUT_RUNTIME_WORKERS'),
                value: about.enable_workers
                    ? t('SETTINGS_STATUS_ENABLED')
                    : t('SETTINGS_STATUS_DISABLED'),
            },
            { label: t('ABOUT_RUNTIME_UPTIME'), value: about.uptime || t('LOADING') },
            { label: t('ABOUT_RUNTIME_STARTED_AT'), value: startedAt },
            { label: t('ABOUT_RUNTIME_SERVER_LANGUAGE'), value: serverLanguageLabel },
        ],
        [
            about.enable_workers,
            about.path,
            about.uptime,
            about.version,
            serverLanguageLabel,
            startedAt,
            t,
        ]
    );

    const buildDetails = useMemo<AboutDetail[]>(
        () => [
            { label: t('ABOUT_BUILD_COMMIT'), value: about.commit_hash || '-' },
            {
                label: t('ABOUT_BUILD_DATE'),
                value: about.build_date
                    ? formatLocalizedTimestamp(about.build_date, appLanguageTag)
                    : t('ABOUT_BUILD_DATE_NOT_INFORMED'),
            },
            { label: t('ABOUT_BUILD_PLATFORM'), value: about.platform || '-' },
            { label: t('ABOUT_BUILD_LANGUAGE'), value: about.lang || '-' },
            { label: t('ABOUT_BUILD_MODE'), value: about.gin_mode || '-' },
            { label: t('ABOUT_BUILD_BACKEND'), value: about.gin_version || '-' },
            { label: t('ABOUT_BUILD_GO'), value: about.go_version || '-' },
            { label: t('ABOUT_BUILD_NODE'), value: about.node_version || '-' },
        ],
        [
            about.build_date,
            about.commit_hash,
            about.gin_mode,
            about.gin_version,
            about.go_version,
            about.lang,
            about.node_version,
            about.platform,
            appLanguageTag,
            t,
        ]
    );

    const tools = useMemo<AboutTool[]>(
        () => [
            {
                title: t('ABOUT_TOOL_ANALYTICS_TITLE'),
                description: t('ABOUT_TOOL_ANALYTICS_DESCRIPTION'),
                href: appRoutes.analytics,
            },
            {
                title: t('ABOUT_TOOL_SETTINGS_TITLE'),
                description: t('ABOUT_TOOL_SETTINGS_DESCRIPTION'),
                href: appRoutes.settings,
            },
            {
                title: t('ABOUT_TOOL_JOBS_TITLE'),
                description: t('ABOUT_TOOL_JOBS_DESCRIPTION'),
                href: appRoutes.jobs,
            },
            {
                title: t('ENV_WIZARD_TITLE'),
                description: t('ABOUT_TOOL_WIZARD_DESCRIPTION'),
                href: appRoutes.configWizard,
            },
        ],
        [t]
    );

    const copyTextWithFeedback = useCallback(
        async (
            text: string,
            setIsCopied: (isCopied: boolean) => void,
            timeoutRef: { current: number | null }
        ) => {
            try {
                await navigator.clipboard.writeText(text);
                setIsCopied(true);
                if (timeoutRef.current !== null) {
                    window.clearTimeout(timeoutRef.current);
                }
                timeoutRef.current = window.setTimeout(() => {
                    setIsCopied(false);
                    timeoutRef.current = null;
                }, COPY_FEEDBACK_TIMEOUT_MS);
            } catch {
                setIsCopied(false);
            }
        },
        []
    );

    const copyCommitHash = useCallback(async () => {
        if (!about.commit_hash) {
            return;
        }
        await copyTextWithFeedback(about.commit_hash, setCopied, copyFeedbackTimeoutRef);
    }, [about.commit_hash, copyTextWithFeedback]);

    const logDir = about.log_dir || '';

    const copyLogDir = useCallback(async () => {
        if (!logDir) {
            return;
        }
        await copyTextWithFeedback(logDir, setLogDirCopied, logDirCopyTimeoutRef);
    }, [logDir, copyTextWithFeedback]);

    return {
        t,
        version: about.version || '-',
        workersEnabled: about.enable_workers,
        runtimeDetails,
        buildDetails,
        tools,
        copied,
        copyCommitHash,
        logDir,
        logDirCopied,
        copyLogDir,
    };
};
