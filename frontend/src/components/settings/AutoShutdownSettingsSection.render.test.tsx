import { screen } from '@testing-library/react';
import { apiBase } from '@/service';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AutoShutdownSettingsSection from './AutoShutdownSettingsSection';

describe('AutoShutdownSettingsSection without mocks', () => {
	afterEach(() => {
		jest.restoreAllMocks();
	});

	it('mounts against an absent backend and shows the load error instead of the form', async () => {
		renderWithoutBackend(<AutoShutdownSettingsSection />);

		expect(screen.getByRole('heading', { level: 2 })).toBeInTheDocument();
		expect((await screen.findAllByRole('alert')).length).toBeGreaterThan(0);
		expect(screen.queryByRole('switch')).not.toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
	});

	it('survives an empty settings object by showing the load error instead of the form', async () => {
		jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

		renderWithoutBackend(<AutoShutdownSettingsSection />);

		expect((await screen.findAllByRole('alert')).length).toBeGreaterThan(0);
		expect(screen.queryByRole('switch')).not.toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
		expect(screen.queryByText('NaN')).not.toBeInTheDocument();
	});
});
