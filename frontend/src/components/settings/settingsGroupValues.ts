import type {
    SettingsConfiguration,
    SettingsGroupName,
    SettingsUpdateGroups,
} from '@/service/configuration';

const groupPickers: {
    [Group in SettingsGroupName]: (settings: SettingsConfiguration) => SettingsUpdateGroups[Group];
} = {
    indexing: ({ indexing }) => ({
        scan_on_startup: indexing.scan_on_startup,
        extract_metadata: indexing.extract_metadata,
        generate_previews: indexing.generate_previews,
        index_document_text: indexing.index_document_text,
        scan_interval_hours: indexing.scan_interval_hours,
    }),
    captures: ({ captures }) => ({ save_path: captures.save_path }),
    ai: ({ ai }) => ({ image_classification: ai.image_classification }),
    players: ({ players }) => ({
        remember_music_queue: players.remember_music_queue,
        remember_video_progress: players.remember_video_progress,
        autoplay_next_video: players.autoplay_next_video,
        image_slideshow_seconds: players.image_slideshow_seconds,
    }),
    appearance: ({ appearance }) => ({
        accent_color: appearance.accent_color,
        reduce_motion: appearance.reduce_motion,
        theme_mode: appearance.theme_mode,
    }),
    language: ({ language }) => ({ current: language.current }),
};

export const pickSettingsGroup = <Group extends SettingsGroupName>(
    settings: SettingsConfiguration,
    group: Group
): SettingsUpdateGroups[Group] => groupPickers[group](settings);
