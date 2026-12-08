import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AIProvidersSettingsSection from './AIProvidersSettingsSection';

describe('AIProvidersSettingsSection without mocks', () => {
    it('mounts against an absent backend and shows the load error without provider cards', async () => {
        renderWithoutBackend(<AIProvidersSettingsSection />);

        expect(screen.getByRole('heading', { level: 2 })).toBeInTheDocument();
        expect((await screen.findAllByRole('alert')).length).toBeGreaterThan(0);
        expect(screen.queryByRole('switch')).not.toBeInTheDocument();
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
