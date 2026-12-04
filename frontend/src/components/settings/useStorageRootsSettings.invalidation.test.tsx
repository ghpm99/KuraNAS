import { act, renderHook } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { createStorageRoot, deleteStorageRoot, updateStorageRoot } from '@/service/storageRoots';
import useStorageRootsSettings from './useStorageRootsSettings';

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

jest.mock('notistack', () => ({
	useSnackbar: () => ({ enqueueSnackbar: jest.fn() }),
}));

jest.mock('@/service/storageRoots', () => ({
	getStorageRoots: jest.fn().mockResolvedValue([]),
	createStorageRoot: jest.fn(),
	updateStorageRoot: jest.fn(),
	deleteStorageRoot: jest.fn(),
}));

const dependentQueryKeys = [['images', 'library'], ['analytics', 'storage'], ['home', 'favorites']];

const renderSettings = () => {
	const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	dependentQueryKeys.forEach((queryKey) => queryClient.setQueryData(queryKey, 'seeded'));
	const wrapper = ({ children }: { children: ReactNode }) => (
		<QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
	);
	const rendered = renderHook(() => useStorageRootsSettings(), { wrapper });
	const invalidatedKeys = () =>
		dependentQueryKeys.filter((queryKey) => queryClient.getQueryState(queryKey)?.isInvalidated);
	return { ...rendered, invalidatedKeys };
};

describe('components/settings/useStorageRootsSettings dependent views', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	it('invalidates the content views after creating, toggling and removing a root', async () => {
		(createStorageRoot as jest.Mock).mockResolvedValue({ id: 1 });
		(updateStorageRoot as jest.Mock).mockResolvedValue({ id: 1 });
		(deleteStorageRoot as jest.Mock).mockResolvedValue(undefined);

		const created = renderSettings();
		act(() => created.result.current.setPath('/mnt/a'));
		await act(async () => created.result.current.handleAdd());
		expect(created.invalidatedKeys()).toEqual(dependentQueryKeys);

		const toggled = renderSettings();
		await act(async () => toggled.result.current.handleToggle(1, false));
		expect(toggled.invalidatedKeys()).toEqual(dependentQueryKeys);

		const removed = renderSettings();
		act(() => removed.result.current.requestRemoval({ id: 1 } as never));
		await act(async () => removed.result.current.confirmRemoval());
		expect(removed.invalidatedKeys()).toEqual(dependentQueryKeys);
	});

	it('leaves the content views untouched when a mutation fails', async () => {
		(createStorageRoot as jest.Mock).mockRejectedValue(new Error('boom'));
		(updateStorageRoot as jest.Mock).mockRejectedValue(new Error('boom'));
		(deleteStorageRoot as jest.Mock).mockRejectedValue(new Error('boom'));

		const failing = renderSettings();
		act(() => failing.result.current.setPath('/mnt/a'));
		await act(async () => failing.result.current.handleAdd());
		await act(async () => failing.result.current.handleToggle(1, true));
		act(() => failing.result.current.requestRemoval({ id: 1 } as never));
		await act(async () => failing.result.current.confirmRemoval());

		expect(failing.invalidatedKeys()).toEqual([]);
	});
});
