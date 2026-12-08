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
import styles from './SettingsIndex.module.css';

const SettingsIndex = () => {
    const { t } = useI18n();
    const navigate = useNavigate();
    const isNarrowScreen = useMediaQuery(viewportMediaQueries.belowTablet);

    const jumpToSection = (event: ChangeEvent<HTMLSelectElement>) => {
        navigate(getSettingsSectionRoute(event.target.value as SettingsSectionId));
    };

    if (isNarrowScreen) {
        return (
            <nav className={styles.compactIndex} aria-label={t('SETTINGS_INDEX_LABEL')}>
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
                    {settingsGroups.map((group) => (
                        <optgroup key={group.id} label={t(group.labelKey)}>
                            {getSettingsSectionsOfGroup(group.id).map((section) => (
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
            {settingsGroups.map((group) => (
                <div key={group.id} className={styles.group}>
                    <p className={styles.groupLabel}>{t(group.labelKey)}</p>
                    <ul className={styles.sectionList}>
                        {getSettingsSectionsOfGroup(group.id).map((section) => (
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
