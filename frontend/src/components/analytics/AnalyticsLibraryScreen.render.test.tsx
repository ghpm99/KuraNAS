import { screen, waitFor } from '@testing-library/react';
import AnalyticsLibraryScreen from './AnalyticsLibraryScreen';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsLibraryScreen without a backend', () => {
    it('mounts with its title and every block showing its own error with retry', async () => {
        renderWithoutBackend(<AnalyticsLibraryScreen />);

        expect(screen.getByText('ANALYTICS_LIBRARY_TITLE')).toBeInTheDocument();
        await waitFor(() =>
            expect(screen.getAllByRole('button', { name: /Tentar novamente/ }).length).toBeGreaterThan(1)
        );
        expect(screen.queryByText('0 B')).not.toBeInTheDocument();
    });
});
