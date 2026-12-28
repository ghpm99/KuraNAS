import {
    getSettingsSectionRoute,
    getSettingsSectionsOfGroup,
    settingsGroups,
    settingsSections,
} from './settingsSections';

const sectionIdsOfGroup = (groupId: Parameters<typeof getSettingsSectionsOfGroup>[0]) =>
    getSettingsSectionsOfGroup(groupId).map((section) => section.id);

describe('settingsSections catalog', () => {
    it('lists the groups in the documented order', () => {
        expect(settingsGroups.map((group) => group.id)).toEqual([
            'general',
            'files',
            'network',
            'media-ai',
            'system',
        ]);
    });

    it('orders the sections of each group as documented', () => {
        expect(sectionIdsOfGroup('general')).toEqual(['appearance', 'language', 'players']);
        expect(sectionIdsOfGroup('files')).toEqual([
            'storage-roots',
            'libraries',
            'indexing',
            'watch-folders',
            'trash',
            'backup',
            'tiering',
        ]);
        expect(sectionIdsOfGroup('network')).toEqual(['access-control', 'webdav']);
        expect(sectionIdsOfGroup('media-ai')).toEqual([
            'ai',
            'ai-providers',
            'yt-dlp',
            'captures',
            'email',
        ]);
        expect(sectionIdsOfGroup('system')).toEqual([
            'auto-shutdown',
            'system-monitor',
            'update',
            'vacuum',
            'vacuum-cloud',
            'about',
        ]);
    });

    it('places every section in exactly one known group with unique ids', () => {
        const knownGroupIds: string[] = settingsGroups.map((group) => group.id);
        const sectionIds = settingsSections.map((section) => section.id);

        expect(new Set(sectionIds).size).toBe(sectionIds.length);
        settingsSections.forEach((section) => expect(knownGroupIds).toContain(section.group));
    });

    it('builds the deep link of a section from its id', () => {
        expect(getSettingsSectionRoute('trash')).toBe('/settings#trash');
        expect(getSettingsSectionRoute('vacuum-cloud')).toBe('/settings#vacuum-cloud');
    });
});
