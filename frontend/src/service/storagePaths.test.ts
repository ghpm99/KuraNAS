jest.mock('./index', () => ({
	apiBase: { post: jest.fn() },
}));

import { apiBase } from './index';
import { checkStoragePath } from './storagePaths';

describe('service/storagePaths', () => {
	it('posts the path and kind and returns the verdict', async () => {
		(apiBase.post as jest.Mock).mockResolvedValue({ data: { ok: false, message: 'motivo' } });

		await expect(checkStoragePath({ path: '/mnt/backup', kind: 'backup_destination' })).resolves.toEqual({
			ok: false,
			message: 'motivo',
		});
		expect(apiBase.post).toHaveBeenCalledWith('/storage-paths/check', {
			path: '/mnt/backup',
			kind: 'backup_destination',
		});
	});
});
