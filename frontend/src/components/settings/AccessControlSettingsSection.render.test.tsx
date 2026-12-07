import { screen } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AccessControlSettingsSection from './AccessControlSettingsSection';

describe('AccessControlSettingsSection without mocks', () => {
	afterEach(() => {
		jest.restoreAllMocks();
	});

	it('mounts against an absent backend and shows the load error instead of crashing', async () => {
		renderWithoutBackend(<AccessControlSettingsSection />);

		expect(screen.getByRole('heading', { level: 2 })).toBeInTheDocument();
		expect((await screen.findAllByRole('alert')).length).toBeGreaterThan(0);
		expect(screen.queryByRole('switch')).not.toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
	});

	it('survives entries missing their fields and a client-ip payload without the access fields', async () => {
		jest.spyOn(apiBase, 'get').mockImplementation(async (url: string) => {
			if (url === '/access-control/ips') return { data: [{ id: 3 }, { id: 4, cidr: '10.0.0.0/8' }] };
			if (url === '/access-control/client-ip') return { data: {} };
			throw new Error(`absent ${url}`);
		});

		renderWithoutBackend(<AccessControlSettingsSection />);

		expect((await screen.findAllByRole('switch')).length).toBe(2);
		expect(screen.getByText('10.0.0.0/8')).toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
		expect(screen.queryByText('Invalid Date')).not.toBeInTheDocument();
	});

	it('treats a null list payload as an empty list', async () => {
		jest.spyOn(apiBase, 'get').mockImplementation(async (url: string) => {
			if (url === '/access-control/ips') return { data: null };
			if (url === '/access-control/client-ip') return { data: { ip: '192.168.0.5' } };
			throw new Error(`absent ${url}`);
		});

		renderWithoutBackend(<AccessControlSettingsSection />);

		expect(await screen.findByText('SETTINGS_ACCESS_CONTROL_EMPTY')).toBeInTheDocument();
		expect(screen.queryByRole('switch')).not.toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
	});
});
