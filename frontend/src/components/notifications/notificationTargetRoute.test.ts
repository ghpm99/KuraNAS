import type { Notification } from '@/types/notification';
import { resolveNotificationTargetRoute } from './notificationTargetRoute';

const buildNotification = (overrides: Partial<Notification>): Notification => ({
	id: 1,
	type: 'info',
	title: 'Title',
	message: 'Message',
	is_read: false,
	created_at: '2026-04-01T12:00:00.000Z',
	group_count: 1,
	is_grouped: false,
	target_type: null,
	target_id: null,
	...overrides,
});

describe('components/notifications/notificationTargetRoute', () => {
	it.each([
		['job', '42', '/jobs/42'],
		['file', '7', '/open-file/7'],
		['capture', '3', '/captures'],
		['ingest_download', '5', '/open-download/5'],
		['takeout_import', '9', '/takeout'],
		['email_account', '2', '/settings#email'],
		['email_message', '7', '/email?message=7'],
		['email_message', 'abc', '/email'],
		['screen', 'backup', '/settings#backup'],
		['screen', 'tiering', '/settings#tiering'],
		['screen', 'indexing', '/settings#indexing'],
		['screen', 'auto_shutdown', '/settings#auto-shutdown'],
		['screen', 'ytdlp', '/settings#yt-dlp'],
		['screen', 'trash', '/settings#trash'],
		['screen', 'update', '/settings#update'],
	])('maps %s/%s to %s', (targetType, targetId, expectedRoute) => {
		const notification = buildNotification({
			target_type: targetType as Notification['target_type'],
			target_id: targetId,
		});
		expect(resolveNotificationTargetRoute(notification)).toBe(expectedRoute);
	});

	it.each([
		[{}],
		[{ target_type: 'unknown_type' as Notification['target_type'], target_id: '1' }],
		[{ target_type: 'job' as const, target_id: null }],
		[{ target_type: 'job' as const, target_id: 'abc' }],
		[{ target_type: 'file' as const, target_id: 'abc' }],
		[{ target_type: 'screen' as const, target_id: 'unknown_screen' }],
		[{ metadata: { event: 'capture_promoted' } }],
		[{ metadata: { event: 'takeout_import_completed' } }],
		[{ group_key: 'capture_upload_result' }],
		[{ group_key: 'ytdlp-update-2026.1' }],
	])('returns undefined for %p', (overrides) => {
		expect(resolveNotificationTargetRoute(buildNotification(overrides))).toBeUndefined();
	});

	it('opens the email screen when an email_message notification has no target id', () => {
		const notification = buildNotification({ target_type: 'email_message', target_id: null });
		expect(resolveNotificationTargetRoute(notification)).toBe('/email');
	});
});
