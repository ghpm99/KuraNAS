import { useMemo, useState } from 'react';
import useI18n from '@/components/i18n/provider/i18nContext';
import { findMatchingSettingsSectionIds } from './settingsSearch';
import { settingsSections } from './settingsSections';

export const useSettingsSearch = () => {
    const { t } = useI18n();
    const [query, setQuery] = useState('');

    const matchingSectionIds = useMemo(() => findMatchingSettingsSectionIds(query, t), [query, t]);
    const isSearching = query.trim() !== '';
    const firstMatchingSectionId =
        settingsSections.find((section) => matchingSectionIds.has(section.id))?.id ?? null;

    return {
        query,
        setQuery,
        clearQuery: () => setQuery(''),
        isSearching,
        matchingSectionIds,
        firstMatchingSectionId,
        hasNoResults: isSearching && firstMatchingSectionId === null,
    };
};

export type SettingsSearch = ReturnType<typeof useSettingsSearch>;
