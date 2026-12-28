import { appRoutes } from '@/app/routes';

export const settingsGroups = [
    { id: 'general', labelKey: 'SETTINGS_GROUP_GENERAL' },
    { id: 'files', labelKey: 'SETTINGS_GROUP_FILES' },
    { id: 'network', labelKey: 'SETTINGS_GROUP_NETWORK' },
    { id: 'media-ai', labelKey: 'SETTINGS_GROUP_MEDIA_AI' },
    { id: 'system', labelKey: 'SETTINGS_GROUP_SYSTEM' },
] as const;

export type SettingsGroupId = (typeof settingsGroups)[number]['id'];

export type SettingsSectionDefinition = {
    id: string;
    group: SettingsGroupId;
    labelKey: string;
    descriptionKey: string;
    searchKeywordsKey?: string;
};

export const settingsSections = [
    {
        id: 'appearance',
        group: 'general',
        labelKey: 'SETTINGS_SECTION_APPEARANCE',
        descriptionKey: 'SETTINGS_SECTION_APPEARANCE_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_APPEARANCE',
    },
    {
        id: 'language',
        group: 'general',
        labelKey: 'SETTINGS_SECTION_LANGUAGE',
        descriptionKey: 'SETTINGS_SECTION_LANGUAGE_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_LANGUAGE',
    },
    {
        id: 'players',
        group: 'general',
        labelKey: 'SETTINGS_SECTION_PLAYERS',
        descriptionKey: 'SETTINGS_SECTION_PLAYERS_DESCRIPTION',
    },
    {
        id: 'storage-roots',
        group: 'files',
        labelKey: 'SETTINGS_STORAGE_ROOTS_TITLE',
        descriptionKey: 'SETTINGS_STORAGE_ROOTS_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_STORAGE_ROOTS',
    },
    {
        id: 'libraries',
        group: 'files',
        labelKey: 'SETTINGS_LIBRARIES_TITLE',
        descriptionKey: 'SETTINGS_LIBRARIES_DESCRIPTION',
    },
    {
        id: 'indexing',
        group: 'files',
        labelKey: 'SETTINGS_SECTION_INDEXING',
        descriptionKey: 'SETTINGS_SECTION_INDEXING_DESCRIPTION',
    },
    {
        id: 'watch-folders',
        group: 'files',
        labelKey: 'SETTINGS_WATCH_FOLDERS_TITLE',
        descriptionKey: 'SETTINGS_WATCH_FOLDERS_DESCRIPTION',
    },
    {
        id: 'trash',
        group: 'files',
        labelKey: 'TRASH_PAGE_TITLE',
        descriptionKey: 'TRASH_PAGE_DESCRIPTION',
    },
    {
        id: 'backup',
        group: 'files',
        labelKey: 'SETTINGS_BACKUP_TITLE',
        descriptionKey: 'SETTINGS_BACKUP_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_BACKUP',
    },
    {
        id: 'tiering',
        group: 'files',
        labelKey: 'SETTINGS_TIERING_TITLE',
        descriptionKey: 'SETTINGS_TIERING_DESCRIPTION',
    },
    {
        id: 'access-control',
        group: 'network',
        labelKey: 'SETTINGS_ACCESS_CONTROL_TITLE',
        descriptionKey: 'SETTINGS_ACCESS_CONTROL_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_ACCESS_CONTROL',
    },
    {
        id: 'webdav',
        group: 'network',
        labelKey: 'SETTINGS_WEBDAV_TITLE',
        descriptionKey: 'SETTINGS_WEBDAV_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_WEBDAV',
    },
    {
        id: 'ai',
        group: 'media-ai',
        labelKey: 'SETTINGS_SECTION_AI',
        descriptionKey: 'SETTINGS_SECTION_AI_DESCRIPTION',
    },
    {
        id: 'ai-providers',
        group: 'media-ai',
        labelKey: 'AI_PROVIDERS_TITLE',
        descriptionKey: 'AI_PROVIDERS_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_AI_PROVIDERS',
    },
    {
        id: 'yt-dlp',
        group: 'media-ai',
        labelKey: 'SETTINGS_YTDLP_TITLE',
        descriptionKey: 'SETTINGS_YTDLP_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_YT_DLP',
    },
    {
        id: 'captures',
        group: 'media-ai',
        labelKey: 'SETTINGS_SECTION_CAPTURES',
        descriptionKey: 'SETTINGS_SECTION_CAPTURES_DESCRIPTION',
    },
    {
        id: 'email',
        group: 'media-ai',
        labelKey: 'SETTINGS_EMAIL_TITLE',
        descriptionKey: 'SETTINGS_EMAIL_HELP',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_EMAIL',
    },
    {
        id: 'auto-shutdown',
        group: 'system',
        labelKey: 'SETTINGS_AUTO_SHUTDOWN_TITLE',
        descriptionKey: 'SETTINGS_AUTO_SHUTDOWN_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_AUTO_SHUTDOWN',
    },
    {
        id: 'system-monitor',
        group: 'system',
        labelKey: 'SETTINGS_SYSTEM_MONITOR_TITLE',
        descriptionKey: 'SETTINGS_SYSTEM_MONITOR_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_SYSTEM_MONITOR',
    },
    {
        id: 'update',
        group: 'system',
        labelKey: 'ABOUT_SECTION_UPDATE_TITLE',
        descriptionKey: 'ABOUT_SECTION_UPDATE_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_UPDATE',
    },
    {
        id: 'vacuum',
        group: 'system',
        labelKey: 'VACUUM_SETTINGS_TITLE',
        descriptionKey: 'VACUUM_SETTINGS_DESCRIPTION',
    },
    {
        id: 'vacuum-cloud',
        group: 'system',
        labelKey: 'VACUUM_CLOUD_SETTINGS_TITLE',
        descriptionKey: 'VACUUM_CLOUD_SETTINGS_DESCRIPTION',
    },
    {
        id: 'about',
        group: 'system',
        labelKey: 'ABOUT',
        descriptionKey: 'SETTINGS_ABOUT_DESCRIPTION',
        searchKeywordsKey: 'SETTINGS_SEARCH_KEYWORDS_ABOUT',
    },
] as const satisfies readonly SettingsSectionDefinition[];

export type SettingsSectionId = (typeof settingsSections)[number]['id'];

export const getSettingsSectionRoute = (sectionId: SettingsSectionId) =>
    `${appRoutes.settings}#${sectionId}`;

export const getSettingsSectionsOfGroup = (groupId: SettingsGroupId) =>
    settingsSections.filter((section) => section.group === groupId);
