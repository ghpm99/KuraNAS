import { appRoutes } from '@/app/routes';
import useI18n from '@/components/i18n/provider/i18nContext';
import { Button } from '@mui/material';
import { BookImage, FileText, LayoutGrid, Music, Upload, Videotape } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link as RouterLink } from 'react-router-dom';
import styles from './HomeScreen.module.css';
import useHomeUploadPicker from './useHomeUploadPicker';

type ShortcutLink = {
    labelKey: string;
    to: string;
    icon: ReactNode;
};

const shortcutLinks: ShortcutLink[] = [
    { labelKey: 'FILES', to: appRoutes.files, icon: <LayoutGrid size={20} /> },
    { labelKey: 'NAV_IMAGES', to: appRoutes.images, icon: <BookImage size={20} /> },
    { labelKey: 'NAV_MUSIC', to: appRoutes.music, icon: <Music size={20} /> },
    { labelKey: 'NAV_VIDEOS', to: appRoutes.videos, icon: <Videotape size={20} /> },
    { labelKey: 'NAV_DOCUMENTS', to: appRoutes.documents, icon: <FileText size={20} /> },
];

const HomeShortcutsBlock = () => {
    const { t } = useI18n();
    const { openFilePicker, pickerInput } = useHomeUploadPicker();

    return (
        <section className={`${styles.panel} ${styles.shortcutsPanel}`}>
            <h2 className={styles.sectionTitle}>{t('HOME_SHORTCUTS_TITLE')}</h2>
            <div className={styles.shortcutList}>
                <Button variant="contained" startIcon={<Upload size={20} />} onClick={openFilePicker}>
                    {t('HOME_SHORTCUT_UPLOAD')}
                </Button>
                {shortcutLinks.map((shortcut) => (
                    <Button
                        key={shortcut.to}
                        component={RouterLink}
                        to={shortcut.to}
                        variant="outlined"
                        startIcon={shortcut.icon}
                    >
                        {t(shortcut.labelKey)}
                    </Button>
                ))}
            </div>
            {pickerInput}
        </section>
    );
};

export default HomeShortcutsBlock;
