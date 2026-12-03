import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsRecentFiles from './AnalyticsRecentFiles';

describe('AnalyticsRecentFiles without a backend', () => {
    it('mounts without crashing and shows an error with retry instead of an empty list', async () => {
        renderWithoutBackend(<AnalyticsRecentFiles />);

        expect(await screen.findByRole('button')).toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_EMPTY')).not.toBeInTheDocument();
    });
});
