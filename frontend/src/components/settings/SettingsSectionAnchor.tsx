import type { ReactNode } from 'react';
import type { SettingsSectionId } from './settingsSections';
import styles from './SettingsScreen.module.css';

type SettingsSectionAnchorProps = {
    sectionId: SettingsSectionId;
    isHidden?: boolean;
    children: ReactNode;
};

const SettingsSectionAnchor = ({ sectionId, isHidden = false, children }: SettingsSectionAnchorProps) => (
    <div id={sectionId} className={styles.anchor} hidden={isHidden}>
        {children}
    </div>
);

export default SettingsSectionAnchor;
