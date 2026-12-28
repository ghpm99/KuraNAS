import { fireEvent, render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import SettingsScreen from './SettingsScreen';
import { getSettingsSectionsOfGroup, settingsGroups, settingsSections } from './settingsSections';

const mockChangeField = jest.fn();
const mockChangeTextField = jest.fn();
const mockFlushGroup = jest.fn();
const mockUseSettingsScreen = jest.fn();
const mockRetryLoad = jest.fn();

jest.mock('./useSettingsScreen', () => ({
    __esModule: true,
    default: () => mockUseSettingsScreen(),
}));

jest.mock('./IndexingScanStatus', () => ({
    __esModule: true,
    default: () => <div>Indexing scan status</div>,
}));

jest.mock('./IndexingPendingStages', () => ({
    __esModule: true,
    default: () => <div>Indexing pending stages</div>,
}));

jest.mock('./IndexingSettingsSection', () => ({
    __esModule: true,
    default: () => <section>Indexing</section>,
}));

jest.mock('./LibrarySettingsSection', () => ({
    __esModule: true,
    default: () => <div>Library Paths Section</div>,
}));

jest.mock('./WatchFoldersSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Watch Folders Section</div>,
}));

jest.mock('./AccessControlSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Access Control Section</div>,
}));

jest.mock('./WebDAVSettingsSection', () => ({
    __esModule: true,
    default: () => <div>WebDAV Section</div>,
}));

jest.mock('./AIProvidersSettingsSection', () => ({
    __esModule: true,
    default: () => <div>AI Providers Section</div>,
}));

jest.mock('./StorageRootsSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Storage Roots Section</div>,
}));

jest.mock('./EmailSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Email Section</div>,
}));

jest.mock('./BackupSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Backup Section</div>,
}));

jest.mock('./TieringSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Tiering Section</div>,
}));
jest.mock('./AutoShutdownSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Auto Shutdown Section</div>,
}));
jest.mock('./SystemMonitorSettingsSection', () => ({
    __esModule: true,
    default: () => null,
}));
jest.mock('./VacuumSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Vacuum Section</div>,
}));
jest.mock('./VacuumCloudSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Vacuum Cloud Section</div>,
}));
jest.mock('./TrashSettingsSection', () => ({
    __esModule: true,
    default: () => <div>Trash Section</div>,
}));

jest.mock('./AboutSettingsSection', () => ({
    __esModule: true,
    default: () => <div>About Section</div>,
}));

jest.mock('./UpdateSettingsSection', () => ({
    __esModule: true,
    default: () => <section>Update Section</section>,
}));

jest.mock('./YtDlpSettingsSection', () => ({
    __esModule: true,
    default: () => <div>yt-dlp Section</div>,
}));
jest.mock('./ImageClassificationBackfill', () => ({
    __esModule: true,
    default: () => <div>Image Classification Backfill</div>,
}));

const createScreenState = (overrides: Record<string, any> = {}) => ({
    t: (key: string, params?: Record<string, string>) => {
        const map: Record<string, string> = {
            SETTINGS_PAGE_TITLE: 'Settings',
            SETTINGS_PAGE_DESCRIPTION: 'Manage runtime preferences.',
            SETTINGS_SUMMARY_WORKERS: 'Workers',
            SETTINGS_STATUS_ENABLED: 'Enabled',
            SETTINGS_STATUS_DISABLED: 'Disabled',
            LANGUAGE: 'Language',
            SETTINGS_SECTION_INDEXING: 'Indexing',
            SETTINGS_SECTION_INDEXING_DESCRIPTION: 'Indexing behavior.',
            SETTINGS_SECTION_AI: 'Artificial Intelligence',
            SETTINGS_SECTION_AI_DESCRIPTION: 'AI usage controls.',
            SETTINGS_AI_IMAGE_CLASSIFICATION: 'Classify images with AI',
            SETTINGS_AI_IMAGE_CLASSIFICATION_HELP: 'Heuristic-only when disabled.',
            SETTINGS_SECTION_PLAYERS: 'Players',
            SETTINGS_SECTION_PLAYERS_DESCRIPTION: 'Playback behavior.',
            SETTINGS_PLAYERS_REMEMBER_MUSIC_QUEUE: 'Remember music queue',
            SETTINGS_PLAYERS_REMEMBER_VIDEO_PROGRESS: 'Remember video progress',
            SETTINGS_PLAYERS_AUTOPLAY_NEXT_VIDEO: 'Autoplay next video',
            SETTINGS_PLAYERS_SLIDESHOW_INTERVAL: 'Slideshow interval',
            SETTINGS_PLAYERS_SLIDESHOW_OPTION: `${params?.seconds ?? ''} seconds`,
            SETTINGS_SECTION_APPEARANCE: 'Appearance',
            SETTINGS_SECTION_APPEARANCE_DESCRIPTION: 'Appearance controls.',
            SETTINGS_APPEARANCE_ACCENT: 'Accent color',
            SETTINGS_APPEARANCE_ACCENT_VIOLET: 'Violet',
            SETTINGS_APPEARANCE_ACCENT_CYAN: 'Cyan',
            SETTINGS_APPEARANCE_ACCENT_ROSE: 'Rose',
            SETTINGS_APPEARANCE_THEME: 'Theme',
            SETTINGS_APPEARANCE_REDUCE_MOTION: 'Reduce motion',
            SETTINGS_SECTION_LANGUAGE: 'Language',
            SETTINGS_SECTION_LANGUAGE_DESCRIPTION: 'Language selection.',
            SETTINGS_LANGUAGE_HELP: 'Translations refresh after saving.',
            ANALYTICS: 'Analytics',
            ABOUT: 'About',
            SAVING: 'Saving...',
            SETTINGS_LOAD_ERROR: 'Unable to load settings.',
            SETTINGS_CAPTURES_SAVE_PATH: 'Save path',
        };
        return map[key] ?? key;
    },
    settings: {
        indexing: {
            workers_enabled: true,
            scan_on_startup: true,
            extract_metadata: true,
            generate_previews: true,
            index_document_text: true,
            scan_interval_hours: 24,
        },
        captures: {
            save_path: '/srv/capturas',
            default_path: '/srv/capturas',
            storage_roots: ['/data'],
        },
    },
    values: {
        indexing: {
            scan_on_startup: true,
            extract_metadata: true,
            generate_previews: true,
            index_document_text: true,
            scan_interval_hours: 24,
        },
        captures: {
            save_path: '/srv/capturas',
        },
        ai: {
            image_classification: true,
        },
        players: {
            remember_music_queue: true,
            remember_video_progress: true,
            autoplay_next_video: true,
            image_slideshow_seconds: 8,
        },
        appearance: { accent_color: 'violet', reduce_motion: false, theme_mode: 'dark' },
        language: { current: 'en-US' },
    },
    isLoading: false,
    isSettingsUnavailable: false,
    loadError: null,
    retryLoad: mockRetryLoad,
    languageOptions: [
        { value: 'en-US', label: 'English' },
        { value: 'pt-BR', label: 'Portuguese' },
    ],
    accentOptions: [
        { value: 'violet', label: 'Violet' },
        { value: 'cyan', label: 'Cyan' },
    ],
    themeModeOptions: [
        { value: 'dark', label: 'Dark' },
        { value: 'light', label: 'Light' },
        { value: 'system', label: 'System' },
    ],
    slideshowOptions: [
        { value: 4, label: '4 seconds' },
        { value: 8, label: '8 seconds' },
    ],
    changeField: mockChangeField,
    changeTextField: mockChangeTextField,
    flushGroup: mockFlushGroup,
    getSaveStatus: () => 'idle',
    getGroupError: () => undefined,
    getFieldError: () => undefined,
    ...overrides,
});

describe('components/settings/SettingsScreen', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockUseSettingsScreen.mockReturnValue(createScreenState());
    });

    it('renders all settings sections without a general save footer', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        expect(screen.getByText('Settings')).toBeInTheDocument();
        expect(screen.getByText('Indexing')).toBeInTheDocument();
        expect(screen.getByText('Players')).toBeInTheDocument();
        expect(screen.getByText('Appearance')).toBeInTheDocument();
        // Language appears in summary chip and section title
        expect(screen.getAllByText('Language').length).toBeGreaterThanOrEqual(1);

        expect(screen.queryByRole('button', { name: 'Reset' })).not.toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'Save changes' })).not.toBeInTheDocument();
    });

    it('renders one group heading per group with its sections in catalog order', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        const groupHeadings = settingsGroups.map((group) =>
            screen.getByRole('heading', { level: 2, name: group.labelKey })
        );
        groupHeadings.forEach((groupHeading, groupPosition) => {
            const group = settingsGroups[groupPosition]!;
            const groupSection = groupHeading.closest('section') as HTMLElement;
            const anchorIds = Array.from(groupSection.querySelectorAll('[id]')).map(
                (anchor) => anchor.id
            );
            const expectedIds = getSettingsSectionsOfGroup(group.id).map(
                (section) => section.id
            );
            expect(anchorIds.filter((anchorId) => expectedIds.includes(anchorId as never))).toEqual(
                expectedIds
            );
        });
        expect(screen.getAllByRole('heading', { level: 1 })).toHaveLength(1);
    });

    it('exposes an anchor for every deep-linkable settings section', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        settingsSections.forEach((section) => {
            expect(document.getElementById(section.id)).not.toBeNull();
        });
    });

    it('hides the sections that do not match the search without unmounting them', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        fireEvent.change(screen.getByRole('searchbox', { name: 'SETTINGS_SEARCH_LABEL' }), {
            target: { value: 'SETTINGS_WEBDAV_TITLE' },
        });

        expect(document.getElementById('webdav')).toBeVisible();
        expect(document.getElementById('trash')).not.toBeVisible();
        expect(document.getElementById('trash')).toBeInTheDocument();
        expect(screen.getByText('SETTINGS_GROUP_NETWORK', { selector: 'h2' }).closest('section')).toBeVisible();
        expect(
            screen.getByText('SETTINGS_GROUP_GENERAL', { selector: 'h2' }).closest('section')
        ).not.toBeVisible();
    });

    it('shows every section again after the search is cleared', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );
        const searchField = screen.getByRole('searchbox');

        fireEvent.change(searchField, { target: { value: 'zzzzzz' } });
        expect(screen.getByText('SETTINGS_SEARCH_NO_RESULTS')).toBeInTheDocument();
        expect(document.getElementById('webdav')).not.toBeVisible();

        fireEvent.keyDown(searchField, { key: 'Escape' });

        settingsSections.forEach((section) => {
            expect(document.getElementById(section.id)).toBeVisible();
        });
    });

    it('scrolls to the section named by the url hash', () => {
        const scrollIntoView = jest.fn();
        Element.prototype.scrollIntoView = scrollIntoView;

        render(
            <MemoryRouter initialEntries={['/settings#appearance']}>
                <SettingsScreen />
            </MemoryRouter>
        );

        expect(scrollIntoView.mock.contexts[0]).toBe(document.getElementById('appearance'));
    });

    it('renders fallback summaries and disabled warnings when runtime configuration is unavailable', () => {
        mockUseSettingsScreen.mockReturnValue(
            createScreenState({
                settings: {
                    indexing: {
                        workers_enabled: false,
                        scan_on_startup: false,
                        extract_metadata: false,
                        generate_previews: false,
                        index_document_text: true,
                        scan_interval_hours: 24,
                    },
                },
                values: {
                    indexing: {
                        scan_on_startup: false,
                        extract_metadata: false,
                        generate_previews: false,
                        index_document_text: true,
                        scan_interval_hours: 24,
                    },
                    ai: {
                        image_classification: false,
                    },
                    players: {
                        remember_music_queue: false,
                        remember_video_progress: false,
                        autoplay_next_video: false,
                        image_slideshow_seconds: 4,
                    },
                    appearance: { accent_color: 'cyan', reduce_motion: true, theme_mode: 'system' },
                    language: { current: 'pt-BR' },
                },
                languageOptions: [{ value: 'pt-BR', label: 'Portuguese' }],
            })
        );

        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        expect(screen.getByText('Workers: Disabled')).toBeInTheDocument();
    });

    it('disables controls while isLoading is true', () => {
        mockUseSettingsScreen.mockReturnValue(
            createScreenState({
                isLoading: true,
            })
        );

        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        expect(screen.getByRole('switch', { name: 'Remember music queue' })).toBeDisabled();
    });

    it('fires the AI image classification switch handler with correct arguments', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        fireEvent.click(screen.getByRole('switch', { name: 'Classify images with AI' }));
        expect(mockChangeField).toHaveBeenCalledWith('ai', 'image_classification', false);
    });

    it('fires player switch handlers with correct arguments', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        fireEvent.click(screen.getByRole('switch', { name: 'Remember music queue' }));
        expect(mockChangeField).toHaveBeenCalledWith('players', 'remember_music_queue', false);

        fireEvent.click(screen.getByRole('switch', { name: 'Remember video progress' }));
        expect(mockChangeField).toHaveBeenCalledWith('players', 'remember_video_progress', false);

        fireEvent.click(screen.getByRole('switch', { name: 'Autoplay next video' }));
        expect(mockChangeField).toHaveBeenCalledWith('players', 'autoplay_next_video', false);
    });

    it('fires appearance reduce_motion switch handler', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        fireEvent.click(screen.getByRole('switch', { name: 'Reduce motion' }));
        expect(mockChangeField).toHaveBeenCalledWith('appearance', 'reduce_motion', true);
    });

    it('renders footer links to analytics and about pages', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        expect(screen.getByText('Analytics')).toBeInTheDocument();
        expect(screen.getByText('About')).toBeInTheDocument();
    });

    it('does not show error alert when hasError is false', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        expect(screen.queryByText('Unable to load settings.')).not.toBeInTheDocument();
    });

    it('changes the players group when slideshow select changes', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        // Open the slideshow select by clicking the MUI select trigger
        const slideshowSelect = screen.getByLabelText('Slideshow interval');
        fireEvent.mouseDown(slideshowSelect);

        // Click the "4 seconds" option in the dropdown
        const option = screen.getByRole('option', { name: '4 seconds' });
        fireEvent.click(option);

        expect(mockChangeField).toHaveBeenCalledWith('players', 'image_slideshow_seconds', 4);
    });

    it('changes the appearance group when accent select changes', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        const accentSelect = screen.getByLabelText('Accent color');
        fireEvent.mouseDown(accentSelect);

        const option = screen.getByRole('option', { name: 'Cyan' });
        fireEvent.click(option);

        expect(mockChangeField).toHaveBeenCalledWith('appearance', 'accent_color', 'cyan');
    });

    it('changes the appearance group when theme select changes', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        fireEvent.mouseDown(screen.getByLabelText('Theme'));
        fireEvent.click(screen.getByRole('option', { name: 'Light' }));

        expect(mockChangeField).toHaveBeenCalledWith('appearance', 'theme_mode', 'light');
    });

    it('changes the language group when language select changes', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        // There are multiple elements with "Language" label; get the select specifically
        const languageSelect = screen
            .getAllByLabelText('Language')
            .find((el) => el.getAttribute('role') === 'combobox')!;
        fireEvent.mouseDown(languageSelect);

        const option = screen.getByRole('option', { name: 'Portuguese' });
        fireEvent.click(option);

        expect(mockChangeField).toHaveBeenCalledWith('language', 'current', 'pt-BR');
    });

    it('saves the captures path through the debounced channel and flushes it on blur', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        const savePathField = screen.getByLabelText('Save path');
        fireEvent.change(savePathField, { target: { value: '/srv/novo' } });
        fireEvent.blur(savePathField);

        expect(mockChangeTextField).toHaveBeenCalledWith('captures', 'save_path', '/srv/novo');
        expect(mockFlushGroup).toHaveBeenCalledWith('captures');
    });

    it('shows the save status and the refusal message of the captures path', () => {
        mockUseSettingsScreen.mockReturnValue(
            createScreenState({
                getSaveStatus: (group: string) => (group === 'captures' ? 'saved' : 'idle'),
                getFieldError: (group: string, field: string) =>
                    group === 'captures' && field === 'save_path' ? 'Path refused' : undefined,
                getGroupError: (group: string) =>
                    group === 'players' ? 'Players refused' : undefined,
            })
        );

        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        expect(screen.getByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
        expect(screen.getByText('Path refused')).toBeInTheDocument();
        expect(screen.getByText('Players refused')).toBeInTheDocument();
    });

    it('renders accent color swatch rows', () => {
        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        // accentOptions has Violet and Cyan; each appears in swatches
        expect(screen.getAllByText('Violet').length).toBeGreaterThanOrEqual(1);
        expect(screen.getAllByText('Cyan').length).toBeGreaterThanOrEqual(1);
    });

    it('shows per-section load errors with retry and no controls when settings failed to load', () => {
        mockUseSettingsScreen.mockReturnValue(createScreenState({ isSettingsUnavailable: true }));

        render(
            <MemoryRouter>
                <SettingsScreen />
            </MemoryRouter>
        );

        expect(screen.getAllByText('SETTINGS_LOAD_ERROR').length).toBeGreaterThanOrEqual(6);
        expect(screen.queryByLabelText('Save path')).not.toBeInTheDocument();
        expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();
        expect(screen.getByText('Indexing scan status')).toBeInTheDocument();
        expect(screen.getByText('Indexing pending stages')).toBeInTheDocument();

        fireEvent.click(screen.getAllByText('SETTINGS_SECTION_RETRY')[0]!);

        expect(mockRetryLoad).toHaveBeenCalledTimes(1);
    });
});
