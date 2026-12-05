import { screen } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import WatchFoldersSettingsSection from './WatchFoldersSettingsSection';

describe('WatchFoldersSettingsSection without mocks', () => {
	afterEach(() => {
		jest.restoreAllMocks();
	});

	it('mounts against an absent backend and shows the load error instead of crashing', async () => {
		renderWithoutBackend(<WatchFoldersSettingsSection />);

		expect(screen.getByRole('heading', { level: 2 })).toBeInTheDocument();
		expect(await screen.findByRole('alert')).toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
	});

	it('survives a folder missing its fields', async () => {
		jest.spyOn(apiBase, 'get').mockResolvedValue({ data: [{ id: 7 }] });

		renderWithoutBackend(<WatchFoldersSettingsSection />);

		expect(await screen.findByRole('button', { name: /Retomar|Resume|RESUME/ })).toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
	});
});
