import { act, renderHook } from '@testing-library/react';
import { defaultSettingsConfiguration } from '@/components/providers/settingsProvider/settingsContext';
import type { SettingsConfiguration } from '@/service/configuration';
import useSettingsAutoSave, { textInputDebounceMs } from './useSettingsAutoSave';

const storedSettings: SettingsConfiguration = {
    ...defaultSettingsConfiguration,
    captures: { save_path: '/srv/capturas', default_path: '/srv', storage_roots: [] },
};

const fallbackErrorMessage = 'Failed to save settings.';

const renderAutoSave = (saveSettings: jest.Mock) =>
    renderHook(() =>
        useSettingsAutoSave({ settings: storedSettings, saveSettings, fallbackErrorMessage })
    );

const refusal = (message: string, field?: string) => ({
    response: { data: { error: message, field } },
});

describe('components/settings/useSettingsAutoSave', () => {
    beforeEach(() => {
        jest.useFakeTimers();
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('serves the stored values of every group before any change', () => {
        const { result } = renderAutoSave(jest.fn());

        expect(result.current.values.appearance).toEqual({
            accent_color: 'violet',
            reduce_motion: false,
            theme_mode: 'dark',
        });
        expect(result.current.getSaveStatus('appearance')).toBe('idle');
    });

    it('sends one request with only the changed group and its current values', async () => {
        const saveSettings = jest.fn().mockResolvedValue(storedSettings);
        const { result } = renderAutoSave(saveSettings);

        await act(async () => {
            result.current.changeField('appearance', 'reduce_motion', true);
        });

        expect(saveSettings).toHaveBeenCalledTimes(1);
        expect(saveSettings).toHaveBeenCalledWith({
            appearance: { accent_color: 'violet', reduce_motion: true, theme_mode: 'dark' },
        });
        expect(result.current.getSaveStatus('appearance')).toBe('saved');
        expect(result.current.getSaveStatus('players')).toBe('idle');
    });

    it('shows the new value right away and reports saving while the request is in flight', async () => {
        let finishSave: (value: unknown) => void = () => undefined;
        const saveSettings = jest.fn().mockReturnValue(
            new Promise((resolve) => {
                finishSave = resolve;
            })
        );
        const { result } = renderAutoSave(saveSettings);

        act(() => {
            result.current.changeField('ai', 'image_classification', false);
        });

        expect(result.current.values.ai.image_classification).toBe(false);
        expect(result.current.getSaveStatus('ai')).toBe('saving');

        await act(async () => finishSave(storedSettings));

        expect(result.current.getSaveStatus('ai')).toBe('saved');
    });

    it('sends the typed text once, after the debounce window', async () => {
        const saveSettings = jest.fn().mockResolvedValue(storedSettings);
        const { result } = renderAutoSave(saveSettings);

        act(() => {
            result.current.changeTextField('captures', 'save_path', '/srv/n');
            result.current.changeTextField('captures', 'save_path', '/srv/nov');
            result.current.changeTextField('captures', 'save_path', '/srv/novo');
        });
        expect(saveSettings).not.toHaveBeenCalled();
        expect(result.current.values.captures.save_path).toBe('/srv/novo');

        await act(async () => {
            jest.advanceTimersByTime(textInputDebounceMs);
        });

        expect(saveSettings).toHaveBeenCalledTimes(1);
        expect(saveSettings).toHaveBeenCalledWith({ captures: { save_path: '/srv/novo' } });
    });

    it('sends the typed text immediately when the field loses focus', async () => {
        const saveSettings = jest.fn().mockResolvedValue(storedSettings);
        const { result } = renderAutoSave(saveSettings);

        act(() => {
            result.current.changeTextField('captures', 'save_path', '/srv/novo');
        });
        await act(async () => {
            result.current.flushGroup('captures');
        });
        await act(async () => {
            jest.advanceTimersByTime(textInputDebounceMs);
        });

        expect(saveSettings).toHaveBeenCalledTimes(1);
    });

    it('does not save an invalid scan interval and keeps the typed value on screen', async () => {
        const saveSettings = jest.fn().mockResolvedValue(storedSettings);
        const { result } = renderAutoSave(saveSettings);

        act(() => {
            result.current.changeTextField('indexing', 'scan_interval_hours', 500);
        });
        await act(async () => {
            result.current.flushGroup('indexing');
            jest.advanceTimersByTime(textInputDebounceMs);
        });

        expect(saveSettings).not.toHaveBeenCalled();
        expect(result.current.values.indexing.scan_interval_hours).toBe(500);
    });

    it('keeps an invalid scan interval out of the request of another indexing change', async () => {
        const saveSettings = jest.fn().mockResolvedValue(storedSettings);
        const { result } = renderAutoSave(saveSettings);

        act(() => {
            result.current.changeTextField('indexing', 'scan_interval_hours', 0);
        });
        await act(async () => {
            result.current.changeField('indexing', 'extract_metadata', false);
        });

        expect(saveSettings).toHaveBeenCalledWith({
            indexing: expect.objectContaining({ extract_metadata: false, scan_interval_hours: 24 }),
        });
        expect(result.current.values.indexing.scan_interval_hours).toBe(0);
    });

    it('reverts the value and exposes the server message at the refused field', async () => {
        const saveSettings = jest
            .fn()
            .mockRejectedValue(refusal('Invalid accent color', 'appearance.accent_color'));
        const { result } = renderAutoSave(saveSettings);

        await act(async () => {
            result.current.changeField('appearance', 'accent_color', 'cyan');
        });

        expect(result.current.values.appearance.accent_color).toBe('violet');
        expect(result.current.getFieldError('appearance', 'accent_color')).toBe(
            'Invalid accent color'
        );
        expect(result.current.getGroupError('appearance')).toBeUndefined();
        expect(result.current.getSaveStatus('appearance')).toBe('idle');
    });

    it('falls back to a section message when the refusal names no known field', async () => {
        const saveSettings = jest.fn().mockRejectedValue(refusal('Refused'));
        const { result } = renderAutoSave(saveSettings);

        await act(async () => {
            result.current.changeField('players', 'autoplay_next_video', false);
        });

        expect(result.current.getGroupError('players')).toBe('Refused');
        expect(result.current.values.players.autoplay_next_video).toBe(true);
    });

    it('uses the generic message when the request fails without a server message', async () => {
        const saveSettings = jest.fn().mockRejectedValue(new Error('offline'));
        const { result } = renderAutoSave(saveSettings);

        await act(async () => {
            result.current.changeField('language', 'current', 'pt-BR');
        });

        expect(result.current.getGroupError('language')).toBe(fallbackErrorMessage);
        expect(result.current.values.language.current).toBe('en-US');
    });

    it('clears the refusal of a field when the user changes it again', async () => {
        const saveSettings = jest
            .fn()
            .mockRejectedValueOnce(refusal('Invalid path', 'captures.save_path'))
            .mockResolvedValue(storedSettings);
        const { result } = renderAutoSave(saveSettings);

        await act(async () => {
            result.current.changeTextField('captures', 'save_path', '/bad');
            result.current.flushGroup('captures');
        });
        expect(result.current.getFieldError('captures', 'save_path')).toBe('Invalid path');

        act(() => {
            result.current.changeTextField('captures', 'save_path', '/good');
        });

        expect(result.current.getFieldError('captures', 'save_path')).toBeUndefined();
    });

    it('sends a pending text change when the screen unmounts before the debounce ends', async () => {
        const saveSettings = jest.fn().mockResolvedValue(storedSettings);
        const { result, unmount } = renderAutoSave(saveSettings);

        act(() => {
            result.current.changeTextField('captures', 'save_path', '/srv/novo');
        });
        unmount();

        expect(saveSettings).toHaveBeenCalledWith({ captures: { save_path: '/srv/novo' } });
    });
});
