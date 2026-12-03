jest.mock('./index', () => ({
	apiBase: {
		get: jest.fn(),
		put: jest.fn(),
		delete: jest.fn(),
	},
}));

import { apiBase } from './index';
import {
	getNotifications,
	getUnreadCount,
	markNotificationAsRead,
	markAllNotificationsAsRead,
	markNotificationAsUnread,
	deleteNotification,
	deleteReadNotifications,
} from './notifications';

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	put: jest.Mock;
	delete: jest.Mock;
};

describe('service/notifications', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	describe('getNotifications', () => {
		it('fetches notifications with default params', async () => {
			const data = { items: [], total: 0 };
			mockedApi.get.mockResolvedValue({ data });
			const result = await getNotifications();
			expect(mockedApi.get).toHaveBeenCalledWith('/notifications', {
				params: {
					page: 1,
					page_size: 20,
					type: undefined,
					is_read: undefined,
				},
			});
			expect(result).toEqual(data);
		});

		it('fetches notifications with custom params', async () => {
			const data = { items: [], total: 0 };
			mockedApi.get.mockResolvedValue({ data });
			const result = await getNotifications({
				page: 2,
				pageSize: 10,
				type: 'info',
				is_read: true,
			});
			expect(mockedApi.get).toHaveBeenCalledWith('/notifications', {
				params: {
					page: 2,
					page_size: 10,
					type: 'info',
					is_read: true,
				},
			});
			expect(result).toEqual(data);
		});
	});

	it('fetches unread count', async () => {
		const data = { count: 5 };
		mockedApi.get.mockResolvedValue({ data });
		const result = await getUnreadCount();
		expect(mockedApi.get).toHaveBeenCalledWith('/notifications/unread-count');
		expect(result).toEqual(data);
	});

	it('marks a notification as read', async () => {
		mockedApi.put.mockResolvedValue({});
		await markNotificationAsRead(42);
		expect(mockedApi.put).toHaveBeenCalledWith('/notifications/42/read');
	});

	it('marks all notifications as read', async () => {
		mockedApi.put.mockResolvedValue({});
		await markAllNotificationsAsRead();
		expect(mockedApi.put).toHaveBeenCalledWith('/notifications/read-all');
	});

	it('throws when the list has no items array', async () => {
		mockedApi.get.mockResolvedValue({ data: { total: 0 } });
		await expect(getNotifications()).rejects.toThrow('invalid notifications response');
	});

	it('marks a notification as unread', async () => {
		mockedApi.put.mockResolvedValue({});
		await markNotificationAsUnread(7);
		expect(mockedApi.put).toHaveBeenCalledWith('/notifications/7/unread');
	});

	it('deletes a notification', async () => {
		mockedApi.delete.mockResolvedValue({ status: 204 });
		await deleteNotification(9);
		expect(mockedApi.delete).toHaveBeenCalledWith('/notifications/9');
	});

	it('deletes read notifications and returns the deleted count', async () => {
		mockedApi.delete.mockResolvedValue({ data: { deleted: 4 } });
		await expect(deleteReadNotifications()).resolves.toEqual({ deleted: 4 });
		expect(mockedApi.delete).toHaveBeenCalledWith('/notifications/read');
	});

	it.each([[{}], [{ deleted: '4' }], [null]])('throws when deleted is not a number: %j', async (data) => {
		mockedApi.delete.mockResolvedValue({ data });
		await expect(deleteReadNotifications()).rejects.toThrow('invalid delete read notifications response');
	});
});
