import { useQuery } from '@tanstack/react-query';
import useI18n from '@/components/i18n/provider/i18nContext';
import { getSettingsSectionRoute } from '@/components/settings/settingsSections';
import { getExternalDependencies } from '@/service/dependencies';
import { extractBackendErrorMessage } from '@/shared/utils/extractBackendErrorMessage';
import { ExternalDependency } from '@/types/dependencies';

const dependencyNameKeys: Record<string, string> = {
    ffmpeg: 'DEPENDENCY_NAME_FFMPEG',
    ytdlp: 'DEPENDENCY_NAME_YTDLP',
    ollama: 'DEPENDENCY_NAME_OLLAMA',
};

const dependencyConfigureLinks: Record<string, { labelKey: string; href: string }> = {
    ytdlp: {
        labelKey: 'DEPENDENCY_CONFIGURE_YTDLP',
        href: getSettingsSectionRoute('yt-dlp'),
    },
    ollama: {
        labelKey: 'DEPENDENCY_CONFIGURE_OLLAMA',
        href: getSettingsSectionRoute('ai-providers'),
    },
};

export const useExternalDependenciesPanel = () => {
    const { t } = useI18n();

    const {
        data: dependencies,
        isLoading: isLoadingDependencies,
        isError: hasLoadFailed,
        error: loadError,
        refetch: refetchDependencies,
    } = useQuery<ExternalDependency[]>({
        queryKey: ['externalDependencies'],
        queryFn: getExternalDependencies,
        refetchOnWindowFocus: false,
    });

    const dependencyRows = (Array.isArray(dependencies) ? dependencies : []).map((dependency) => {
        const nameKey = dependencyNameKeys[dependency.name];
        const configureLink = dependencyConfigureLinks[dependency.name];
        return {
            name: dependency.name,
            displayName: nameKey ? t(nameKey) : dependency.name,
            isInstalled: dependency.installed === true,
            versionLabel: dependency.version
                ? t('DEPENDENCY_VERSION', { version: dependency.version })
                : '',
            enables: dependency.enables,
            unavailableWithout: dependency.unavailable_without,
            configureLabel: configureLink ? t(configureLink.labelKey) : '',
            configureHref: configureLink?.href ?? '',
        };
    });

    return {
        t,
        dependencyRows,
        isLoadingDependencies,
        hasLoadFailed: hasLoadFailed || (!isLoadingDependencies && !Array.isArray(dependencies)),
        loadErrorMessage: extractBackendErrorMessage(loadError) ?? t('ERROR_DEPENDENCIES_STATUS'),
        retryLoad: () => void refetchDependencies(),
    };
};
