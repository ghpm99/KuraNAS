import useI18n from '@/components/i18n/provider/i18nContext';
import type { KeyboardEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import { getSettingsSectionRoute, type SettingsSectionId } from './settingsSections';
import type { SettingsSearch } from './useSettingsSearch';
import { scrollToSettingsSection } from './useSettingsHashScroll';
import styles from './SettingsIndex.module.css';

type SettingsSearchFieldProps = {
    search: SettingsSearch;
};

const SettingsSearchField = ({ search }: SettingsSearchFieldProps) => {
    const { t } = useI18n();
    const navigate = useNavigate();

    const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
        if (event.key === 'Escape') {
            search.clearQuery();
            return;
        }
        if (event.key === 'Enter' && search.firstMatchingSectionId) {
            navigate(getSettingsSectionRoute(search.firstMatchingSectionId as SettingsSectionId));
            scrollToSettingsSection(search.firstMatchingSectionId);
        }
    };

    return (
        <div className={styles.searchField}>
            <input
                type="search"
                className={styles.searchInput}
                aria-label={t('SETTINGS_SEARCH_LABEL')}
                placeholder={t('SETTINGS_SEARCH_PLACEHOLDER')}
                value={search.query}
                onChange={(event) => search.setQuery(event.target.value)}
                onKeyDown={handleKeyDown}
            />
            {search.isSearching ? (
                <button
                    type="button"
                    className={styles.searchClearButton}
                    aria-label={t('SETTINGS_SEARCH_CLEAR')}
                    onClick={search.clearQuery}
                >
                    <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true" focusable="false">
                        <path
                            d="M3 3l10 10M13 3L3 13"
                            stroke="currentColor"
                            strokeWidth="1.5"
                            strokeLinecap="round"
                        />
                    </svg>
                </button>
            ) : null}
        </div>
    );
};

export default SettingsSearchField;
