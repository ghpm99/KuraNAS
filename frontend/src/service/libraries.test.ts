jest.mock('./index', () => ({
	apiBase: {
		get: jest.fn(),
		put: jest.fn(),
		post: jest.fn(),
	},
}));

import { apiBase } from './index';
import { checkLibraryPath, getLibraries, updateLibrary } from './libraries';

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	put: jest.Mock;
	post: jest.Mock;
};

describe('service/libraries', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	it('gets libraries', async () => {
		const response = [
			{ category: 'images', path: '/data/Imagens' },
			{ category: 'videos', path: '/data/Videos' },
		];
		mockedApi.get.mockResolvedValue({ data: response });

		const result = await getLibraries();

		expect(mockedApi.get).toHaveBeenCalledWith('/libraries');
		expect(result).toEqual(response);
	});

	it('treats a null libraries response as an empty list', async () => {
		mockedApi.get.mockResolvedValue({ data: null });

		await expect(getLibraries()).resolves.toEqual([]);
	});

	it('rejects a libraries response that is not a list', async () => {
		mockedApi.get.mockResolvedValue({ data: {} });

		await expect(getLibraries()).rejects.toThrow('invalid libraries response');
	});

	it('updates a library path', async () => {
		const response = { category: 'music', path: '/data/Musicas' };
		mockedApi.put.mockResolvedValue({ data: response });

		const result = await updateLibrary('music', { path: '/data/Musicas' });

		expect(mockedApi.put).toHaveBeenCalledWith('/libraries/music', {
			path: '/data/Musicas',
		});
		expect(result).toEqual(response);
	});

	it('checks a library path with POST /libraries/:category/check and the exact body', async () => {
		const verdict = { ok: true, message: 'usable' };
		mockedApi.post.mockResolvedValue({ data: verdict });

		const checkedVerdict = await checkLibraryPath('videos', '/data/Videos');

		expect(mockedApi.post).toHaveBeenCalledWith('/libraries/videos/check', {
			path: '/data/Videos',
		});
		expect(checkedVerdict).toEqual(verdict);
	});
});
