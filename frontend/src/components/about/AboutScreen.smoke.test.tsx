import { screen, waitFor } from '@testing-library/react';
import { apiBase } from '@/service';
import { expectRendersWithoutBackend, renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import { AboutProvider } from '@/components/providers/aboutProvider';
import AboutScreen from './AboutScreen';

describe('AboutScreen (no-mock render)', () => {
    afterEach(() => {
        jest.restoreAllMocks();
    });

    it('renders without throwing when the backend is unavailable', () => {
        expectRendersWithoutBackend(
            <AboutProvider>
                <AboutScreen />
            </AboutProvider>
        );
    });

    it('renders without throwing when the about payload is empty', async () => {
        const getSpy = jest.spyOn(apiBase, 'get').mockResolvedValue({ data: {} });

        renderWithoutBackend(
            <AboutProvider>
                <AboutScreen />
            </AboutProvider>
        );

        await waitFor(() => expect(getSpy).toHaveBeenCalledWith('/configuration/about'));
        expect(screen.queryByText('undefined')).not.toBeInTheDocument();
    });
});
