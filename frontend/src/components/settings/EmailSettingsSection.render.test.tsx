import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import EmailSettingsSection from './EmailSettingsSection';

describe('EmailSettingsSection without mocks', () => {
	it('mounts against an absent backend and shows the status load error instead of crashing', async () => {
		renderWithoutBackend(<EmailSettingsSection />);

		expect(screen.getByRole('heading', { level: 2 })).toBeInTheDocument();
		expect(await screen.findByRole('alert')).toBeInTheDocument();
		expect(screen.queryByText('undefined')).not.toBeInTheDocument();
	});
});
