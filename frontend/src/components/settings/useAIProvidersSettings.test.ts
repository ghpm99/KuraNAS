import { act, renderHook } from '@testing-library/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { deleteOllamaModel, pullOllamaModel } from '@/service/ollama';
import useAIProvidersSettings from './useAIProvidersSettings';

const mockEnqueueSnackbar = jest.fn();
const mockInvalidateQueries = jest.fn().mockResolvedValue(undefined);
const mockSetQueryData = jest.fn();

jest.mock('@tanstack/react-query', () => ({
	useQuery: jest.fn(),
	useMutation: jest.fn(),
	useQueryClient: jest.fn(),
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

jest.mock('notistack', () => ({
	useSnackbar: () => ({ enqueueSnackbar: mockEnqueueSnackbar }),
}));

jest.mock('@/service/aiProviders', () => ({
	getAIProviders: jest.fn(),
}));

jest.mock('@/service/ollama', () => ({
	getOllamaStatus: jest.fn(),
	pullOllamaModel: jest.fn(),
	deleteOllamaModel: jest.fn(),
}));

jest.mock('@/service/jobs', () => ({
	getJob: jest.fn(),
}));

const mockedUseQuery = useQuery as jest.Mock;
const mockedUseMutation = useMutation as jest.Mock;
const mockedUseQueryClient = useQueryClient as jest.Mock;
const mockedPullModel = pullOllamaModel as jest.Mock;
const mockedDeleteModel = deleteOllamaModel as jest.Mock;

const providersData = [
	{
		name: 'ollama',
		enabled: false,
		model: 'llama3.1',
		base_url: 'http://localhost:11434',
		priority: 0,
		params: { timeout_seconds: 120, keep_alive: '5m' },
		requires_api_key: false,
		api_key_configured: true,
	},
	{
		name: 'openai',
		enabled: false,
		model: 'gpt-4o-mini',
		base_url: 'https://api.openai.com/v1',
		priority: 1,
		params: { timeout_seconds: 30 },
		requires_api_key: true,
		api_key_configured: false,
	},
];

const ollamaStatus = {
	reachable: true,
	version: '0.5.0',
	base_url: 'http://localhost:11434',
	models: [{ name: 'llama3.1:latest', size: 100, digest: 'abc', modified_at: '' }],
};

let jobData: unknown;

describe('components/settings/useAIProvidersSettings', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		jobData = undefined;
		mockedUseQueryClient.mockReturnValue({
			setQueryData: (_key: unknown, updater: unknown) => {
				mockSetQueryData(_key, updater);
				if (typeof updater === 'function') {
					(updater as (current: unknown) => unknown)(providersData);
				}
			},
			invalidateQueries: mockInvalidateQueries,
		});
		mockedUseQuery.mockImplementation(({ queryKey }: { queryKey: unknown[] }) => {
			if (queryKey[0] === 'ai-providers') {
				return { data: providersData, isLoading: false, isError: false };
			}
			if (queryKey[0] === 'ollama-status') {
				return { data: ollamaStatus, isLoading: false };
			}
			return { data: jobData };
		});
		mockedUseMutation.mockImplementation(
			({ mutationFn, onSuccess }: { mutationFn: (arg: unknown) => Promise<unknown>; onSuccess?: (r: unknown) => void }) => ({
				mutateAsync: async (arg: unknown) => {
					const result = await mutationFn(arg);
					onSuccess?.(result);
					return result;
				},
				isPending: false,
			})
		);
		mockedPullModel.mockResolvedValue({ job_id: 99 });
		mockedDeleteModel.mockResolvedValue(undefined);
	});

	it('starts a model pull', async () => {
		const { result } = renderHook(() => useAIProvidersSettings());

		act(() => {
			result.current.setPullModelName('llama3.1');
		});
		await act(async () => {
			await result.current.handlePull();
		});

		expect(mockedPullModel).toHaveBeenCalledWith('llama3.1');
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('AI_OLLAMA_PULL_STARTED', { variant: 'info' });
	});

	it('deletes a model and refreshes status', async () => {
		const { result } = renderHook(() => useAIProvidersSettings());

		await act(async () => {
			await result.current.handleDeleteModel('llama3.1:latest');
		});

		expect(mockedDeleteModel).toHaveBeenCalledWith('llama3.1:latest');
		expect(mockInvalidateQueries).toHaveBeenCalledWith({ queryKey: ['ollama-status'] });
	});

	it('surfaces an error snackbar when the pull request fails', async () => {
		mockedPullModel.mockRejectedValue(new Error('down'));
		const { result } = renderHook(() => useAIProvidersSettings());

		act(() => {
			result.current.setPullModelName('llama3.1');
		});
		await act(async () => {
			await result.current.handlePull();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('AI_OLLAMA_PULL_ERROR', { variant: 'error' });
	});

	it('does not pull when the model name is blank', async () => {
		const { result } = renderHook(() => useAIProvidersSettings());

		await act(async () => {
			await result.current.handlePull();
		});

		expect(mockedPullModel).not.toHaveBeenCalled();
	});

	it('surfaces an error snackbar when deleting a model fails', async () => {
		mockedDeleteModel.mockRejectedValue(new Error('nope'));
		const { result } = renderHook(() => useAIProvidersSettings());

		await act(async () => {
			await result.current.handleDeleteModel('llama3.1:latest');
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('AI_OLLAMA_MODEL_DELETE_ERROR', { variant: 'error' });
	});

	it('finishes the pull when the tracked job completes', async () => {
		jobData = { id: 99, type: 'ollama_pull', status: 'completed', progress: { progress: 100 } };
		const { result } = renderHook(() => useAIProvidersSettings());

		act(() => {
			result.current.setPullModelName('llama3.1');
		});
		await act(async () => {
			await result.current.handlePull();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('AI_OLLAMA_PULL_COMPLETED', { variant: 'success' });
	});

	it('handles missing provider and status data gracefully', () => {
		mockedUseQuery.mockImplementation(({ queryKey }: { queryKey: unknown[] }) => {
			if (queryKey[0] === 'ai-providers') {
				return { data: undefined, isLoading: true, isError: false };
			}
			if (queryKey[0] === 'ollama-status') {
				return { data: undefined, isLoading: true };
			}
			return { data: jobData };
		});

		const { result } = renderHook(() => useAIProvidersSettings());

		expect(result.current.providers).toEqual([]);
		expect(result.current.ollamaStatus).toBeUndefined();
		expect(result.current.pullProgress).toBe(0);
	});

	it('reports a failed pull job', async () => {
		jobData = { id: 99, type: 'ollama_pull', status: 'failed', progress: { progress: 0 } };
		const { result } = renderHook(() => useAIProvidersSettings());

		act(() => {
			result.current.setPullModelName('llama3.1');
		});
		await act(async () => {
			await result.current.handlePull();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('AI_OLLAMA_PULL_ERROR', { variant: 'error' });
	});

	it('stops polling and warns when the pull job finishes with failures', async () => {
		jobData = { id: 99, type: 'ollama_pull', status: 'partial_fail', progress: { progress: 40 } };
		const { result } = renderHook(() => useAIProvidersSettings());

		act(() => {
			result.current.setPullModelName('llama3.1');
		});
		await act(async () => {
			await result.current.handlePull();
		});

		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('AI_OLLAMA_PULL_ERROR', { variant: 'warning' });
		expect(result.current.isPulling).toBe(false);
	});
});
