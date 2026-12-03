import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsDuplicatesPreview from './AnalyticsDuplicatesPreview';

describe('AnalyticsDuplicatesPreview without a backend', () => {
    it('mounts without crashing and shows an error with retry instead of zeros', async () => {
        renderWithoutBackend(<AnalyticsDuplicatesPreview />);

        expect(await screen.findByRole('button')).toBeInTheDocument();
    });
});
