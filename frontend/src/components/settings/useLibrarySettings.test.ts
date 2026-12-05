import { act, renderHook } from '@testing-library/react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import useLibrarySettings from './useLibrarySettings';

const mockMutateAsync = jest.fn();
const mockSetQueryData = jest.fn();
const mockEnqueueSnackbar = jest.fn();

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

jest.mock('@/service/libraries', () => ({
	getLibraries: jest.fn(),
	updateLibrary: jest.fn(),
}));

const mockedUseQuery = useQuery as jest.Mock;
const mockedUseMutation = useMutation as jest.Mock;
const mockedUseQueryClient = useQueryClient as jest.Mock;

describe('components/settings/useLibrarySettings', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedUseQueryClient.mockReturnValue({
			setQueryData: mockSetQueryData,
		});
		mockedUseQuery.mockReturnValue({
			refetch: jest.fn(),
			data: [
				{ category: 'images', path: '/data/Imagens' },
				{ category: 'music', path: '/data/Musicas' },
			],
			isLoading: false,
			isError: false,
		});
		mockedUseMutation.mockReturnValue({
			mutateAsync: mockMutateAsync,
			isPending: false,
		});
	});

	it('exposes ordered libraries and category labels', () => {
		const { result } = renderHook(() => useLibrarySettings());
		const firstLibrary = result.current.libraries[0];

		expect(result.current.libraries).toHaveLength(4);
		expect(firstLibrary).toBeDefined();
		expect(firstLibrary?.category).toBe('images');
		expect(firstLibrary?.path).toBe('/data/Imagens');
		expect(result.current.getCategoryLabel('videos')).toBe('LIBRARY_VIDEOS');
	});

	it('updates local path state', () => {
		const { result } = renderHook(() => useLibrarySettings());

		act(() => {
			result.current.setPath('documents', '/data/Documentos');
		});

		const documentsLibrary = result.current.libraries[3];
		expect(documentsLibrary).toBeDefined();
		expect(documentsLibrary?.path).toBe('/data/Documentos');
	});

	it('saves category and shows success snackbar', async () => {
		mockMutateAsync.mockResolvedValue(undefined);
		const { result } = renderHook(() => useLibrarySettings());

		await act(async () => {
			await result.current.handleSave('images');
		});

		expect(mockMutateAsync).toHaveBeenCalledWith({
			category: 'images',
			path: '/data/Imagens',
		});
		expect(mockEnqueueSnackbar).toHaveBeenCalledWith('SETTINGS_LIBRARY_SAVED', {
			variant: 'success',
		});
	});

	it('keeps a row locked while its own save is in flight even after another row finishes', async () => {
		const pendingSaveResolvers: Array<() => void> = [];
		mockMutateAsync.mockImplementation(
			() => new Promise<void>((resolve) => pendingSaveResolvers.push(resolve))
		);
		const { result } = renderHook(() => useLibrarySettings());

		let imagesSave: Promise<void> = Promise.resolve();
		let musicSave: Promise<void> = Promise.resolve();
		act(() => {
			imagesSave = result.current.handleSave('images');
			musicSave = result.current.handleSave('music');
		});
		expect(result.current.isCategorySaving('images')).toBe(true);
		expect(result.current.isCategorySaving('music')).toBe(true);
		expect(result.current.isCategorySaving('videos')).toBe(false);

		await act(async () => {
			pendingSaveResolvers[0]?.();
			await imagesSave;
		});
		expect(result.current.isCategorySaving('images')).toBe(false);
		expect(result.current.isCategorySaving('music')).toBe(true);

		await act(async () => {
			pendingSaveResolvers[1]?.();
			await musicSave;
		});
		expect(result.current.isCategorySaving('music')).toBe(false);
	});

	it('keeps the server message on the failed row and clears it when that path is edited', async () => {
		mockMutateAsync.mockRejectedValue({ response: { data: { error: 'path outside roots' } } });
		const { result } = renderHook(() => useLibrarySettings());

		await act(async () => {
			await result.current.handleSave('music');
		});

		expect(result.current.libraries[1]?.saveErrorMessage).toBe('path outside roots');
		expect(result.current.libraries[0]?.saveErrorMessage).toBeUndefined();
		expect(result.current.isCategorySaving('images')).toBe(false);
		expect(mockEnqueueSnackbar).not.toHaveBeenCalled();

		act(() => {
			result.current.setPath('music', '/data/Outra');
		});

		expect(result.current.libraries[1]?.saveErrorMessage).toBeUndefined();
	});

	it('falls back to the translated save error when the server sends no message', async () => {
		mockMutateAsync.mockRejectedValue(new Error('fail'));
		const { result } = renderHook(() => useLibrarySettings());

		await act(async () => {
			await result.current.handleSave('music');
		});

		expect(result.current.libraries[1]?.saveErrorMessage).toBe('SETTINGS_LIBRARY_SAVE_ERROR');
	});
});
