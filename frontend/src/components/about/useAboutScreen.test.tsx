import { act, renderHook } from '@testing-library/react';
import { useAboutScreen } from './useAboutScreen';

const mockClipboard = {
    writeText: jest.fn(),
};

const useAboutMock = jest.fn(() => ({
    version: '1.0.0',
    path: '/root',
    enable_workers: true,
    uptime: '1h',
    statup_time: 'invalid-date',
    commit_hash: 'abc123',
    platform: 'linux',
    lang: 'en',
    gin_mode: 'release',
    gin_version: '1.0',
    go_version: '1.20',
    node_version: '18',
}));

jest.mock('@/components/providers/aboutProvider/AboutContext', () => ({
    useAbout: () => useAboutMock(),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string) => key,
    }),
}));

describe('useAboutScreen', () => {
    beforeEach(() => {
        jest.useFakeTimers();
        mockClipboard.writeText.mockReset();
        Object.defineProperty(navigator, 'clipboard', {
            value: mockClipboard,
            configurable: true,
        });
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    it('formats runtime details and handles copy feedback', async () => {
        const { result } = renderHook(() => useAboutScreen());

        expect(result.current.runtimeDetails[4]?.value).toBe('invalid-date');

        mockClipboard.writeText.mockResolvedValue(undefined);
        await act(async () => {
            await result.current.copyCommitHash();
        });
        expect(result.current.copied).toBe(true);

        act(() => {
            jest.runOnlyPendingTimers();
        });
        expect(result.current.copied).toBe(false);
    });

    it('does not copy when commit hash is missing', async () => {
        useAboutMock.mockReturnValueOnce({
            version: '1.0.0',
            path: '/root',
            enable_workers: true,
            uptime: '1h',
            statup_time: '2023-01-01T00:00:00Z',
            commit_hash: '',
            platform: 'linux',
            lang: 'en',
            gin_mode: 'release',
            gin_version: '1.0',
            go_version: '1.20',
            node_version: '18',
        });

        const { result } = renderHook(() => useAboutScreen());

        await act(async () => {
            await result.current.copyCommitHash();
        });

        expect(mockClipboard.writeText).not.toHaveBeenCalled();
        expect(result.current.copied).toBe(false);
    });

    const buildAboutPayload = (overrides: Record<string, unknown>) => ({
        version: '1.0.0',
        path: '/root',
        enable_workers: true,
        uptime: '1h',
        statup_time: '2026-12-07 23:40:20',
        commit_hash: 'abc123',
        platform: 'linux',
        lang: 'en',
        gin_mode: 'release',
        gin_version: '1.0',
        go_version: '1.20',
        node_version: '18',
        ...overrides,
    });

    const findDetail = (details: { label: string; value: string }[], label: string) =>
        details.find((detail) => detail.label === label)?.value;

    it('shows start date, build date and server language from the full payload', () => {
        useAboutMock.mockReturnValueOnce(
            buildAboutPayload({
                startup_time: '2026-12-07T23:40:20-03:00',
                build_date: '2026-11-30T10:00:00Z',
                server_language: 'pt-BR',
            })
        );

        const { result } = renderHook(() => useAboutScreen());

        const expectedStartDate = new Intl.DateTimeFormat(undefined, {
            dateStyle: 'short',
            timeStyle: 'short',
        }).format(new Date('2026-12-07T23:40:20-03:00'));
        const expectedBuildDate = new Intl.DateTimeFormat(undefined, {
            dateStyle: 'short',
            timeStyle: 'short',
        }).format(new Date('2026-11-30T10:00:00Z'));
        expect(findDetail(result.current.runtimeDetails, 'ABOUT_RUNTIME_STARTED_AT')).toBe(
            expectedStartDate
        );
        expect(findDetail(result.current.buildDetails, 'ABOUT_BUILD_DATE')).toBe(expectedBuildDate);
        expect(findDetail(result.current.runtimeDetails, 'ABOUT_RUNTIME_SERVER_LANGUAGE')).toBe(
            'pt-BR'
        );
    });

    it('falls back to the legacy start time when startup_time is absent', () => {
        useAboutMock.mockReturnValueOnce(buildAboutPayload({}));

        const { result } = renderHook(() => useAboutScreen());

        const startedAt = findDetail(result.current.runtimeDetails, 'ABOUT_RUNTIME_STARTED_AT');
        expect(startedAt).not.toBe('-');
        expect(startedAt).not.toBe('');
        expect(findDetail(result.current.runtimeDetails, 'ABOUT_RUNTIME_SERVER_LANGUAGE')).toBe(
            '-'
        );
    });

    it('shows the not-informed text when build_date is empty', () => {
        useAboutMock.mockReturnValueOnce(buildAboutPayload({ build_date: '' }));

        const { result } = renderHook(() => useAboutScreen());

        expect(findDetail(result.current.buildDetails, 'ABOUT_BUILD_DATE')).toBe(
            'ABOUT_BUILD_DATE_NOT_INFORMED'
        );
    });
});
