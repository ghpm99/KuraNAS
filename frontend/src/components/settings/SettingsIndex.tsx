import useI18n from '@/components/i18n/provider/i18nContext';
import { viewportMediaQueries } from '@/theme/visualTokens';
import { Link, useNavigate } from 'react-router-dom';
import { useMediaQuery } from '@mui/material';
import type { ChangeEvent } from 'react';
import {
    getSettingsSectionRoute,
    getSettingsSectionsOfGroup,
    settingsGroups,
    type SettingsSectionId,
} from './settingsSections';
import SettingsSearchField from './SettingsSearchField';
import type { SettingsSearch } from './useSettingsSearch';
import styles from './SettingsIndex.module.css';

type SettingsIndexProps = {
    search: SettingsSearch;
};

const SettingsIndex = ({ search }: SettingsIndexProps) => {
    const { t } = useI18n();
    const navigate = useNavigate();
    const isNarrowScreen = useMediaQuery(viewportMediaQueries.belowTablet);

    const jumpToSection = (event: ChangeEvent<HTMLSelectElement>) => {
        navigate(getSettingsSectionRoute(event.target.value as SettingsSectionId));
    };

    const visibleGroups = settingsGroups
        .map((group) => ({
            group,
            sections: getSettingsSectionsOfGroup(group.id).filter((section) =>
                search.matchingSectionIds.has(section.id)
            ),
        }))
        .filter(({ sections }) => sections.length > 0);

    const searchControls = (
        <>
            <SettingsSearchField search={search} />
            {search.hasNoResults ? (
                <p className={styles.noResults} role="status">
                    {t('SETTINGS_SEARCH_NO_RESULTS')}
                </p>
            ) : null}
        </>
    );

    if (isNarrowScreen) {
        return (
            <nav className={styles.compactIndex} aria-label={t('SETTINGS_INDEX_LABEL')}>
                {searchControls}
                <label className={styles.compactLabel} htmlFor="settings-index-select">
                    {t('SETTINGS_INDEX_JUMP_TO')}
                </label>
                <select
                    id="settings-index-select"
                    className={styles.compactSelect}
                    value=""
                    onChange={jumpToSection}
                >
                    <option value="" disabled>
                        {t('SETTINGS_INDEX_JUMP_TO')}
                    </option>
                    {visibleGroups.map(({ group, sections }) => (
                        <optgroup key={group.id} label={t(group.labelKey)}>
                            {sections.map((section) => (
                                <option key={section.id} value={section.id}>
                                    {t(section.labelKey)}
                                </option>
                            ))}
                        </optgroup>
                    ))}
                </select>
            </nav>
        );
    }

    return (
        <nav className={styles.sideIndex} aria-label={t('SETTINGS_INDEX_LABEL')}>
            {searchControls}
            {visibleGroups.map(({ group, sections }) => (
                <div key={group.id} className={styles.group}>
                    <p className={styles.groupLabel}>{t(group.labelKey)}</p>
                    <ul className={styles.sectionList}>
                        {sections.map((section) => (
                            <li key={section.id}>
                                <Link
                                    className={styles.sectionLink}
                                    to={getSettingsSectionRoute(section.id)}
                                >
                                    {t(section.labelKey)}
                                </Link>
                            </li>
                        ))}
                    </ul>
                </div>
            ))}
        </nav>
    );
};

export default SettingsIndex;
