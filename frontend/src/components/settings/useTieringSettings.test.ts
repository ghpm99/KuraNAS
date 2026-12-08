import { act, renderHook } from '@testing-library/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { updateTieringSettings } from '@/service/tiering';
import useTieringSettings, { tieringStatusKey } from './useTieringSettings';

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

jest.mock('@/service/tiering', () => ({
	getTieringSettings: jest.fn(),
	updateTieringSettings: jest.fn(),
	getTieringStatus: jest.fn(),
	getTieringUsage: jest.fn(),
}));

const mockedUseQuery = useQuery as jest.Mock;
const mockedUseMutation = useMutation as jest.Mock;
const mockedUseQueryClient = useQueryClient as jest.Mock;
const mockedUpdateTieringSettings = updateTieringSettings as jest.Mock;

const sampleSettings = {
	enabled: true,
	cold_dir_path: '/mnt/cold',
	min_age_days: 90,
	min_size_bytes: 1048576,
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

const sampleUsage = { hot_files: 10, hot_bytes: 1000, cold_files: 4, cold_bytes: 400 };

const mockQueries = (
	overrides: Record<string, { data?: unknown; isLoading?: boolean; isError?: boolean }> = {}
) => {
	mockedUseQuery.mockImplementation(({ queryKey }: { queryKey: string[] }) => {
		const defaults: Record<string, unknown> = {
			'tiering-settings': sampleSettings,
			'tiering-status': sampleStatus,
			'tiering-usage': sampleUsage,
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

describe('components/settings/useTieringSettings', () => {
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
		const { result } = renderHook(() => useTieringSettings());

		expect(result.current.form).toEqual(sampleSettings);
		expect(result.current.statusQuery.data).toEqual(sampleStatus);
		expect(result.current.usageQuery.data).toEqual(sampleUsage);
		expect(result.current.saveStatus).toBe('idle');
	});

	it('has no form and reports a load error when the settings query fails', () => {
		mockQueries({ 'tiering-settings': { data: undefined, isError: true } });
		const { result } = renderHook(() => useTieringSettings());

		expect(result.current.form).toBeNull();
		expect(result.current.hasLoadError).toBe(true);
	});

	it('has no form and reports a load error when the settings payload is malformed', () => {
		mockQueries({ 'tiering-settings': { data: { enabled: 'yes' } } });
		const { result } = renderHook(() => useTieringSettings());

		expect(result.current.form).toBeNull();
		expect(result.current.hasLoadError).toBe(true);
	});

	it('is loading, not failed, while the settings are still loading', () => {
		mockQueries({ 'tiering-settings': { data: undefined, isLoading: true } });
		const { result } = renderHook(() => useTieringSettings());

		expect(result.current.isLoading).toBe(true);
		expect(result.current.hasLoadError).toBe(false);
	});

	it('refreshes the usage only when a running status becomes final', () => {
		mockQueries({ 'tiering-status': { data: { ...sampleStatus, status: 'running' } } });
		const { rerender } = renderHook(() => useTieringSettings());
		expect(mockInvalidateQueries).not.toHaveBeenCalledWith({ queryKey: ['tiering-usage'] });

		mockQueries({ 'tiering-status': { data: sampleStatus } });
		rerender();

		expect(mockInvalidateQueries).toHaveBeenCalledWith({ queryKey: ['tiering-usage'] });
		expect(mockInvalidateQueries).toHaveBeenCalledWith({
			queryKey: ['tiering-last-run-report'],
		});
	});

	it('saves a change at once with the whole object and reports it as saved', async () => {
		mockedUpdateTieringSettings.mockResolvedValue(sampleSettings);
		const { result } = renderHook(() => useTieringSettings());

		await act(async () => {
			result.current.changeField('enabled', false);
		});

		expect(mockedUpdateTieringSettings).toHaveBeenCalledTimes(1);
		expect(mockedUpdateTieringSettings).toHaveBeenCalledWith({
			...sampleSettings,
			enabled: false,
		});
		expect(mockInvalidateQueries).toHaveBeenCalledWith({ queryKey: ['tiering-settings'] });
		expect(result.current.saveStatus).toBe('saved');
	});

	it('does not save an out-of-range number', async () => {
		const { result } = renderHook(() => useTieringSettings());

		await act(async () => {
			result.current.changeTextField('min_size_bytes', 0);
			result.current.flushPendingValues();
		});

		expect(mockedUpdateTieringSettings).not.toHaveBeenCalled();
	});

	it('reverts to the stored value and shows the backend message at the rejected field', async () => {
		mockedUpdateTieringSettings.mockRejectedValue({
			response: { data: { error: 'diretório inválido', field: 'cold_dir_path' } },
		});
		const { result } = renderHook(() => useTieringSettings());

		await act(async () => {
			result.current.changeField('cold_dir_path', '/mnt/frio');
		});

		expect(result.current.form?.cold_dir_path).toBe('/mnt/cold');
		expect(result.current.getFieldError('cold_dir_path')).toBe('diretório inválido');
		expect(result.current.sectionError).toBeUndefined();
		expect(result.current.saveStatus).toBe('idle');
	});

	it('falls back to the generic save error at section level without a backend message', async () => {
		mockedUpdateTieringSettings.mockRejectedValue(new Error('network'));
		const { result } = renderHook(() => useTieringSettings());

		await act(async () => {
			result.current.changeField('enabled', false);
		});

		expect(result.current.sectionError).toBe('SETTINGS_TIERING_SAVE_ERROR');
		expect(result.current.form?.enabled).toBe(true);
	});

	it('maps job statuses to i18n keys with a queued fallback', () => {
		expect(tieringStatusKey('completed')).toBe('SETTINGS_TIERING_STATUS_COMPLETED');
		expect(tieringStatusKey('failed')).toBe('SETTINGS_TIERING_STATUS_FAILED');
		expect(tieringStatusKey('partial_fail')).toBe('SETTINGS_TIERING_STATUS_PARTIAL_FAIL');
		expect(tieringStatusKey('running')).toBe('SETTINGS_TIERING_STATUS_RUNNING');
		expect(tieringStatusKey('canceled')).toBe('SETTINGS_TIERING_STATUS_CANCELED');
		expect(tieringStatusKey('whatever')).toBe('SETTINGS_TIERING_STATUS_QUEUED');
	});
});
