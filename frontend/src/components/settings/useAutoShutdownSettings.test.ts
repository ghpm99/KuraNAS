import { act, renderHook } from '@testing-library/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { getSuggestedShutdownTime, updateAutoShutdownSettings } from '@/service/autoShutdown';
import useAutoShutdownSettings from './useAutoShutdownSettings';

const mockEnqueueSnackbar = jest.fn();
const mockSetQueryData = jest.fn();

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

jest.mock('notistack', () => ({
	useSnackbar: () => ({ enqueueSnackbar: mockEnqueueSnackbar }),
}));

jest.mock('@/service/autoShutdown', () => ({
	getAutoShutdownSettings: jest.fn(),
	updateAutoShutdownSettings: jest.fn(),
	getSuggestedShutdownTime: jest.fn(),
}));

const mockedUseQuery = useQuery as jest.Mock;
const mockedUseMutation = useMutation as jest.Mock;
const mockedUseQueryClient = useQueryClient as jest.Mock;
const mockedUpdate = updateAutoShutdownSettings as jest.Mock;
const mockedSuggest = getSuggestedShutdownTime as jest.Mock;

const sampleSettings = {
	enabled: true,
	time: '03:00',
	grace_period_seconds: 60,
};

const mockSettingsQuery = (
	overrides: { data?: unknown; isLoading?: boolean; isError?: boolean } = {}
) => {
	mockedUseQuery.mockReturnValue({
		data: sampleSettings,
		isLoading: false,
		isError: false,
		...overrides,
	});
};

const mockMutations = () => {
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
};

describe('components/settings/useAutoShutdownSettings', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedUseQueryClient.mockReturnValue({ setQueryData: mockSetQueryData });
		mockSettingsQuery();
		mockMutations();
	});

	it('mirrors the persisted settings', () => {
		const { result } = renderHook(() => useAutoShutdownSettings());

		expect(result.current.form).toEqual(sampleSettings);
		expect(result.current.suggestion).toBeNull();
		expect(result.current.hasError).toBe(false);
	});

	it('has no form and reports an error when the settings are malformed', () => {
		mockSettingsQuery({ data: {} });
		const { result } = renderHook(() => useAutoShutdownSettings());

		expect(result.current.form).toBeNull();
		expect(result.current.hasError).toBe(true);
	});

	it('has no form and no error while loading', () => {
		mockSettingsQuery({ data: undefined, isLoading: true });
		const { result } = renderHook(() => useAutoShutdownSettings());

		expect(result.current.form).toBeNull();
		expect(result.current.hasError).toBe(false);
	});

	it('exposes the saved next_run_at and null when the server omits it', () => {
		mockSettingsQuery({
			data: { ...sampleSettings, next_run_at: '2026-12-08T03:00:00-03:00' },
		});
		const { result, rerender } = renderHook(() => useAutoShutdownSettings());
		expect(result.current.nextRunAt).toBe('2026-12-08T03:00:00-03:00');

		mockSettingsQuery();
		rerender();
		expect(result.current.nextRunAt).toBeNull();
	});

	it('saves a changed switch immediately and stores the response', async () => {
		const savedSettings = { ...sampleSettings, enabled: false };
		mockedUpdate.mockResolvedValue(savedSettings);
		const { result } = renderHook(() => useAutoShutdownSettings());

		await act(async () => {
			result.current.changeField('enabled', false);
		});

		expect(mockedUpdate).toHaveBeenCalledWith({ ...sampleSettings, enabled: false });
		expect(mockSetQueryData).toHaveBeenCalledWith(['auto-shutdown-settings'], savedSettings);
		expect(result.current.saveStatus).toBe('saved');
	});

	it('does not save a grace period outside the allowed range', async () => {
		const { result } = renderHook(() => useAutoShutdownSettings());

		await act(async () => {
			result.current.changeTextField('grace_period_seconds', 29);
			result.current.flushPendingValues();
		});

		expect(mockedUpdate).not.toHaveBeenCalled();
	});

	it('does not save an empty time', async () => {
		const { result } = renderHook(() => useAutoShutdownSettings());

		await act(async () => {
			result.current.changeTextField('time', '');
			result.current.flushPendingValues();
		});

		expect(mockedUpdate).not.toHaveBeenCalled();
	});

	it('shows the backend message verbatim at section level when the save fails', async () => {
		mockedUpdate.mockRejectedValue({ response: { data: { error: 'horário inválido' } } });
		const { result } = renderHook(() => useAutoShutdownSettings());

		await act(async () => {
			result.current.changeField('enabled', false);
		});

		expect(result.current.sectionError).toBe('horário inválido');
		expect(result.current.form?.enabled).toBe(true);
	});

	it('falls back to the generic save error without a backend message', async () => {
		mockedUpdate.mockRejectedValue(new Error('network'));
		const { result } = renderHook(() => useAutoShutdownSettings());

		await act(async () => {
			result.current.changeField('enabled', false);
		});

		expect(result.current.sectionError).toBe('SETTINGS_AUTO_SHUTDOWN_SAVE_ERROR');
	});

	it('applies an available suggestion to the time and saves it', async () => {
		mockedSuggest.mockResolvedValue({ available: true, time: '02:15', sample_size: 9 });
		mockedUpdate.mockResolvedValue({ ...sampleSettings, time: '02:15' });
		const { result } = renderHook(() => useAutoShutdownSettings());

		await act(async () => {
			await result.current.handleSuggest();
		});

		expect(result.current.suggestion).toEqual({
			available: true,
			time: '02:15',
			sample_size: 9,
		});
		expect(mockedUpdate).toHaveBeenCalledWith({ ...sampleSettings, time: '02:15' });
	});

	it('keeps the time when the suggestion is unavailable', async () => {
		mockedSuggest.mockResolvedValue({ available: false, time: '', sample_size: 1 });
		const { result } = renderHook(() => useAutoShutdownSettings());

		await act(async () => {
			await result.current.handleSuggest();
		});

		expect(result.current.suggestion).toEqual({ available: false, time: '', sample_size: 1 });
		expect(result.current.form?.time).toBe('03:00');
		expect(mockedUpdate).not.toHaveBeenCalled();
	});

	it('reports a suggestion failure', async () => {
		mockedSuggest.mockRejectedValue(new Error('network'));
		const { result } = renderHook(() => useAutoShutdownSettings());

		await act(async () => {
			await result.current.handleSuggest();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR', {
			variant: 'error',
		});
	});
});
