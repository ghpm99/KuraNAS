jest.mock('./index', () => ({
	apiBase: { get: jest.fn(), post: jest.fn(), put: jest.fn(), delete: jest.fn() },
}));

import { apiBase } from './index';
import {
	createWatchFolder,
	deleteWatchFolder,
	getWatchFolders,
	setWatchFolderEnabled,
} from './watchFolders';

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	post: jest.Mock;
	put: jest.Mock;
	delete: jest.Mock;
};

const fullPayload = {
	id: 3,
	path: '/mnt/entrada',
	label: 'Entrada',
	enabled: true,
	situation: 'unavailable',
	last_scan_at: '2026-12-01T10:00:00Z',
	imported_count: 12,
};

describe('service/watchFolders', () => {
	beforeEach(() => jest.clearAllMocks());

	it('lists folders mapping the snake_case payload', async () => {
		mockedApi.get.mockResolvedValue({ data: [fullPayload] });

		await expect(getWatchFolders()).resolves.toEqual([
			{
				id: 3,
				path: '/mnt/entrada',
				label: 'Entrada',
				enabled: true,
				situation: 'unavailable',
				lastScanAt: '2026-12-01T10:00:00Z',
				importedCount: 12,
			},
		]);
		expect(mockedApi.get).toHaveBeenCalledWith('/watch-folders');
	});

	it('defaults missing fields and derives the situation from enabled', async () => {
		mockedApi.get.mockResolvedValue({ data: [{ id: 1, enabled: true }, { situation: 'x' }, null] });

		const folders = await getWatchFolders();

		expect(folders[0]).toEqual({
			id: 1,
			path: '',
			label: '',
			enabled: true,
			situation: 'active',
			lastScanAt: undefined,
			importedCount: 0,
		});
		expect(folders[1]).toMatchObject({ id: 0, enabled: false, situation: 'paused' });
		expect(folders[2]).toMatchObject({ id: 0, situation: 'paused' });
	});

	it('treats a non-array payload as an empty list', async () => {
		mockedApi.get.mockResolvedValue({ data: { error: 'x' } });

		await expect(getWatchFolders()).resolves.toEqual([]);
	});

	it('posts path and label to create', async () => {
		mockedApi.post.mockResolvedValue({ data: fullPayload });

		await expect(createWatchFolder({ path: '/mnt/entrada', label: 'Entrada' })).resolves.toMatchObject({
			id: 3,
		});
		expect(mockedApi.post).toHaveBeenCalledWith('/watch-folders', {
			path: '/mnt/entrada',
			label: 'Entrada',
		});
	});

	it('puts only the enabled flag to pause and resume', async () => {
		mockedApi.put.mockResolvedValue({ data: fullPayload });

		await setWatchFolderEnabled(3, false);
		await setWatchFolderEnabled(3, true);

		expect(mockedApi.put).toHaveBeenNthCalledWith(1, '/watch-folders/3', { enabled: false });
		expect(mockedApi.put).toHaveBeenNthCalledWith(2, '/watch-folders/3', { enabled: true });
	});

	it('deletes by id', async () => {
		mockedApi.delete.mockResolvedValue({ data: undefined });

		await deleteWatchFolder(3);

		expect(mockedApi.delete).toHaveBeenCalledWith('/watch-folders/3');
	});
});
