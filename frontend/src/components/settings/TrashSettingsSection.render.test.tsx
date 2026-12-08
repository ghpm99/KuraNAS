import { screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import TrashSettingsSection from './TrashSettingsSection';

describe('TrashSettingsSection without mocks', () => {
    it('mounts against an absent backend with the retention field and a link to the trash screen', async () => {
        renderWithoutBackend(<TrashSettingsSection />);

        expect(
            screen.getByRole('heading', { level: 2, name: 'TRASH_PAGE_TITLE' })
        ).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'SETTINGS_TRASH_OPEN' })).toHaveAttribute(
            'href',
            '/trash'
        );
        const retentionInput = await screen.findByRole('spinbutton');
        await waitFor(() => expect(retentionInput).toBeEnabled());
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
