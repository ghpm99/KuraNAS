import { act, renderHook } from '@testing-library/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { updateBackupSettings } from '@/service/backup';
import useBackupSettings, { backupStatusKey } from './useBackupSettings';

const mockInvalidateQueries = jest.fn();

jest.mock('@tanstack/react-query', () => ({
    useQuery: jest.fn(),
    useMutation: jest.fn(),
    useQueryClient: jest.fn(),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
    __esModule: true,
    default: () => ({
        t: (key: string) => key,
    }),
}));

jest.mock('@/service/backup', () => ({
    getBackupSettings: jest.fn(),
    updateBackupSettings: jest.fn(),
    getBackupStatus: jest.fn(),
    getBackupPending: jest.fn(),
}));

const mockedUseQuery = useQuery as jest.Mock;
const mockedUseMutation = useMutation as jest.Mock;
const mockedUseQueryClient = useQueryClient as jest.Mock;
const mockedUpdateBackupSettings = updateBackupSettings as jest.Mock;

const sampleSettings = {
    enabled: true,
    destination_path: '/mnt/backup',
    retention_days: 30,
    interval_hours: 24,
};

const sampleStatus = {
    enabled: true,
    has_run: true,
    job_id: 7,
    status: 'completed',
    started_at: '2026-06-12T10:00:00Z',
    ended_at: '2026-06-12T10:05:00Z',
    last_error: '',
};

const mockQueries = (
    overrides: Record<string, { data?: unknown; isLoading?: boolean; isError?: boolean }> = {}
) => {
    mockedUseQuery.mockImplementation(({ queryKey }: { queryKey: string[] }) => {
        const defaults: Record<string, unknown> = {
            'backup-settings': sampleSettings,
            'backup-status': sampleStatus,
            'backup-pending': { pending_files: 3 },
        };
        const key = queryKey[0] as string;
        return {
            data: defaults[key],
            isLoading: false,
            isError: false,
            ...(overrides[key] ?? {}),
        };
    });
};

describe('components/settings/useBackupSettings', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockedUseQueryClient.mockReturnValue({ invalidateQueries: mockInvalidateQueries });
        mockQueries();
        mockedUseMutation.mockImplementation(
            ({
                mutationFn,
                onSuccess,
            }: {
                mutationFn: (args: unknown) => Promise<unknown>;
                onSuccess?: (result: unknown) => void;
            }) => ({
                mutateAsync: async (args: unknown) => {
                    const result = await mutationFn(args);
                    onSuccess?.(result);
                    return result;
                },
                isPending: false,
            })
        );
    });

    it('mirrors the stored settings while nothing is pending', () => {
        const { result } = renderHook(() => useBackupSettings());

        expect(result.current.form).toEqual(sampleSettings);
        expect(result.current.statusQuery.data).toEqual(sampleStatus);
        expect(result.current.pendingQuery.data).toEqual({ pending_files: 3 });
        expect(result.current.saveStatus).toBe('idle');
    });

    it('has no form and reports a load error when the settings query fails', () => {
        mockQueries({ 'backup-settings': { data: undefined, isError: true } });
        const { result } = renderHook(() => useBackupSettings());

        expect(result.current.form).toBeNull();
        expect(result.current.hasLoadError).toBe(true);
    });

    it('has no form and reports a load error when the settings payload is malformed', () => {
        mockQueries({ 'backup-settings': { data: { enabled: 'yes' } } });
        const { result } = renderHook(() => useBackupSettings());

        expect(result.current.form).toBeNull();
        expect(result.current.hasLoadError).toBe(true);
    });

    it('is loading, not failed, while the settings are still loading', () => {
        mockQueries({ 'backup-settings': { data: undefined, isLoading: true } });
        const { result } = renderHook(() => useBackupSettings());

        expect(result.current.isLoading).toBe(true);
        expect(result.current.hasLoadError).toBe(false);
    });

    it('refreshes the pending only when a running status becomes final', () => {
        mockQueries({ 'backup-status': { data: { ...sampleStatus, status: 'running' } } });
        const { rerender } = renderHook(() => useBackupSettings());
        expect(mockInvalidateQueries).not.toHaveBeenCalledWith({ queryKey: ['backup-pending'] });

        mockQueries({ 'backup-status': { data: sampleStatus } });
        rerender();

        expect(mockInvalidateQueries).toHaveBeenCalledWith({ queryKey: ['backup-pending'] });
        expect(mockInvalidateQueries).toHaveBeenCalledWith({
            queryKey: ['backup-last-run-report'],
        });
    });

    it('saves a change at once with the whole object and reports it as saved', async () => {
        mockedUpdateBackupSettings.mockResolvedValue(sampleSettings);
        const { result } = renderHook(() => useBackupSettings());

        await act(async () => {
            result.current.changeField('enabled', false);
        });

        expect(mockedUpdateBackupSettings).toHaveBeenCalledTimes(1);
        expect(mockedUpdateBackupSettings).toHaveBeenCalledWith({
            ...sampleSettings,
            enabled: false,
        });
        expect(mockInvalidateQueries).toHaveBeenCalledWith({ queryKey: ['backup-settings'] });
        expect(result.current.saveStatus).toBe('saved');
    });

    it('reverts to the stored value and shows the backend message at the rejected field', async () => {
        mockedUpdateBackupSettings.mockRejectedValue({
            response: { data: { error: 'destino inválido', field: 'destination_path' } },
        });
        const { result } = renderHook(() => useBackupSettings());

        await act(async () => {
            result.current.changeField('destination_path', '/mnt/cold');
        });

        expect(result.current.form?.destination_path).toBe('/mnt/backup');
        expect(result.current.getFieldError('destination_path')).toBe('destino inválido');
        expect(result.current.sectionError).toBeUndefined();
        expect(result.current.saveStatus).toBe('idle');
    });

    it('falls back to the generic save error at section level without a backend message', async () => {
        mockedUpdateBackupSettings.mockRejectedValue(new Error('network'));
        const { result } = renderHook(() => useBackupSettings());

        await act(async () => {
            result.current.changeField('enabled', false);
        });

        expect(result.current.sectionError).toBe('SETTINGS_BACKUP_SAVE_ERROR');
        expect(result.current.form?.enabled).toBe(true);
    });

    it('maps job statuses to i18n keys with a queued fallback', () => {
        expect(backupStatusKey('completed')).toBe('SETTINGS_BACKUP_STATUS_COMPLETED');
        expect(backupStatusKey('failed')).toBe('SETTINGS_BACKUP_STATUS_FAILED');
        expect(backupStatusKey('partial_fail')).toBe('SETTINGS_BACKUP_STATUS_PARTIAL_FAIL');
        expect(backupStatusKey('running')).toBe('SETTINGS_BACKUP_STATUS_RUNNING');
        expect(backupStatusKey('canceled')).toBe('SETTINGS_BACKUP_STATUS_CANCELED');
        expect(backupStatusKey('whatever')).toBe('SETTINGS_BACKUP_STATUS_QUEUED');
    });
});
