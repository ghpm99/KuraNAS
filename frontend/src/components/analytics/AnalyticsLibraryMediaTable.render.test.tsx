import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsLibraryMediaTable from './AnalyticsLibraryMediaTable';

describe('AnalyticsLibraryMediaTable without a backend', () => {
    it('mounts without crashing and shows an error with retry instead of zeros', async () => {
        renderWithoutBackend(<AnalyticsLibraryMediaTable />);

        expect(await screen.findByRole('button')).toBeInTheDocument();
        expect(screen.queryByText('0')).not.toBeInTheDocument();
    });
});
